package pipeline

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Deimvis/go-ext/go1.25/xoptional"
	"github.com/stretchr/testify/require"

	"github.com/Deimvis/showcase-video-tooling/src/media"
	"github.com/Deimvis/showcase-video-tooling/src/models"
)

func requireFfmpeg(t *testing.T) {
	t.Helper()
	_, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	_, err = exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe not installed")
	}
}

func generateTestVideo(t *testing.T, client *media.Client, outPath string, durationS string, size string, fps string) {
	t.Helper()
	err := client.RunFfmpeg(context.Background(), []string{
		"-f", "lavfi", "-i", "testsrc2=size=" + size + ":rate=" + fps + ":duration=" + durationS,
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000:duration=" + durationS,
		"-c:v", "libx264", "-preset", "ultrafast", "-crf", "28", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "128k",
		outPath,
	})
	require.NoError(t, err)
}

func generateTestAudio(t *testing.T, client *media.Client, outPath string, durationS string) {
	t.Helper()
	err := client.RunFfmpeg(context.Background(), []string{
		"-f", "lavfi", "-i", "sine=frequency=523:sample_rate=48000:duration=" + durationS,
		"-c:a", "aac", "-b:a", "128k",
		outPath,
	})
	require.NoError(t, err)
}

func fastEncodeOptions() models.EncodeOptions {
	return models.EncodeOptions{
		Crf:          28,
		Preset:       "ultrafast",
		AudioBitrate: "128k",
	}
}

func TestServiceEndToEnd(t *testing.T) {
	requireFfmpeg(t)
	ctx := context.Background()
	client := media.NewClient(media.NewExecRunner())
	svc := NewService(client)
	dir := t.TempDir()

	srcVideo := filepath.Join(dir, "src.mp4")
	generateTestVideo(t, client, srcVideo, "4", "320x180", "24")
	srcVideo2 := filepath.Join(dir, "src2.mp4")
	generateTestVideo(t, client, srcVideo2, "2", "160x120", "24")
	trackAudio := filepath.Join(dir, "track.m4a")
	generateTestAudio(t, client, trackAudio, "9.5")

	loopPath := filepath.Join(dir, "loop.mp4")
	t.Run("loop crossfade single cycle", func(t *testing.T) {
		res, err := svc.Loop(ctx, models.LoopRequest{
			InputFilePath:  srcVideo,
			OutputFilePath: xoptional.New(loopPath),
			Method:         models.LoopMethodCrossfade,
			CrossfadeS:     0.5,
			RepeatCount:    1,
			Encode:         fastEncodeOptions(),
		})
		require.NoError(t, err)
		require.Equal(t, 84, res.FrameCount)
		require.InDelta(t, 3.5, res.OutputDurationS, 1e-3)
		actInfo, err := svc.Probe(ctx, loopPath)
		require.NoError(t, err)
		require.True(t, actInfo.Video.HasValue())
		require.True(t, actInfo.Audio.HasValue())
		require.Equal(t, 84, actInfo.Video.Value().FrameCount)
		require.InDelta(t, 3.5, actInfo.Video.Value().DurationS, 0.05)
	})
	t.Run("loop crossfade repeated 3x", func(t *testing.T) {
		outPath := filepath.Join(dir, "loop3.mp4")
		res, err := svc.Loop(ctx, models.LoopRequest{
			InputFilePath:  srcVideo,
			OutputFilePath: xoptional.New(outPath),
			Method:         models.LoopMethodCrossfade,
			CrossfadeS:     0.5,
			RepeatCount:    3,
			Encode:         fastEncodeOptions(),
		})
		require.NoError(t, err)
		require.Equal(t, 252, res.FrameCount)
		actInfo, err := svc.Probe(ctx, outPath)
		require.NoError(t, err)
		require.Equal(t, 252, actInfo.Video.Value().FrameCount)
		require.InDelta(t, 10.5, actInfo.Video.Value().DurationS, 0.05)
	})
	t.Run("loop pingpong", func(t *testing.T) {
		outPath := filepath.Join(dir, "pingpong.mp4")
		res, err := svc.Loop(ctx, models.LoopRequest{
			InputFilePath:  srcVideo2,
			OutputFilePath: xoptional.New(outPath),
			Method:         models.LoopMethodPingPong,
			RepeatCount:    1,
			IsMuted:        true,
			Encode:         fastEncodeOptions(),
		})
		require.NoError(t, err)
		require.Equal(t, 94, res.FrameCount)
		actInfo, err := svc.Probe(ctx, outPath)
		require.NoError(t, err)
		require.Equal(t, 94, actInfo.Video.Value().FrameCount)
		require.False(t, actInfo.Audio.HasValue())
	})
	t.Run("repeat multiple mismatched videos", func(t *testing.T) {
		outPath := filepath.Join(dir, "repeated.mp4")
		res, err := svc.Repeat(ctx, models.RepeatRequest{
			InputFilePaths: []string{loopPath, srcVideo2},
			OutputFilePath: xoptional.New(outPath),
			RepeatCount:    2,
			Encode:         fastEncodeOptions(),
		})
		require.NoError(t, err)
		require.Equal(t, (84+48)*2, res.FrameCount)
		actInfo, err := svc.Probe(ctx, outPath)
		require.NoError(t, err)
		require.Equal(t, 264, actInfo.Video.Value().FrameCount)
		require.Equal(t, 320, actInfo.Video.Value().Width)
		require.Equal(t, 180, actInfo.Video.Value().Height)
	})
	t.Run("fit-audio speedup-last matches audio duration", func(t *testing.T) {
		outPath := filepath.Join(dir, "fit_speedup.mp4")
		res, err := svc.FitAudio(ctx, models.FitAudioRequest{
			VideoFilePaths: []string{loopPath},
			AudioFilePath:  trackAudio,
			OutputFilePath: xoptional.New(outPath),
			FitMode:        models.FitModeSpeedupLast,
			AudioFadeOutS:  0.5,
			Encode:         fastEncodeOptions(),
		})
		require.NoError(t, err)
		require.Len(t, res.Segments, 3)
		require.InDelta(t, 1.0, res.Segments[0].SpeedFactor, 1e-3)
		require.InDelta(t, 1.0, res.Segments[1].SpeedFactor, 1e-3)
		require.Greater(t, res.Segments[2].SpeedFactor, 1.3)
		actInfo, err := svc.Probe(ctx, outPath)
		require.NoError(t, err)
		require.True(t, actInfo.Video.HasValue())
		require.True(t, actInfo.Audio.HasValue())
		require.Equal(t, res.FrameCount, actInfo.Video.Value().FrameCount)
		require.InDelta(t, res.OutputDurationS, actInfo.Video.Value().DurationS, 0.06)
		require.InDelta(t, res.OutputDurationS, actInfo.Audio.Value().DurationS, 0.08)
	})
	t.Run("fit-audio uniform with two clips", func(t *testing.T) {
		outPath := filepath.Join(dir, "fit_uniform.mp4")
		res, err := svc.FitAudio(ctx, models.FitAudioRequest{
			VideoFilePaths: []string{loopPath, srcVideo2},
			AudioFilePath:  trackAudio,
			OutputFilePath: xoptional.New(outPath),
			FitMode:        models.FitModeUniform,
			Encode:         fastEncodeOptions(),
		})
		require.NoError(t, err)
		actInfo, err := svc.Probe(ctx, outPath)
		require.NoError(t, err)
		require.Equal(t, res.FrameCount, actInfo.Video.Value().FrameCount)
		require.InDelta(t, res.OutputDurationS, actInfo.Video.Value().DurationS, 0.06)
	})
	t.Run("macos-wallpaper exports muted hevc mov and executable install script", func(t *testing.T) {
		outPath := filepath.Join(dir, "wall.mov")
		res, err := svc.MacosWallpaper(ctx, models.MacosWallpaperRequest{
			InputFilePath:          loopPath,
			OutputFilePath:         xoptional.New(outPath),
			IsWritingInstallScript: true,
			TargetWidth:            xoptional.New(480),
			TargetHeight:           xoptional.New(270),
			Encode:                 fastEncodeOptions(),
		})
		require.NoError(t, err)
		require.Equal(t, outPath, res.OutputFilePath)
		require.NotEmpty(t, res.InstallScriptFilePath)
		stat, err := os.Stat(res.InstallScriptFilePath)
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o755), stat.Mode().Perm())
		actInfo, err := svc.Probe(ctx, outPath)
		require.NoError(t, err)
		require.True(t, actInfo.Video.HasValue())
		require.False(t, actInfo.Audio.HasValue())
		require.Equal(t, "hevc", actInfo.Video.Value().CodecName)
		require.Equal(t, 480, actInfo.Video.Value().Width)
		require.Equal(t, 270, actInfo.Video.Value().Height)
		require.Equal(t, 84, actInfo.Video.Value().FrameCount)
	})
	t.Run("wallpaper-static generates macbook and phone pngs", func(t *testing.T) {
		outDir := filepath.Join(dir, "static")
		res, err := svc.StaticWallpaper(ctx, models.StaticWallpaperRequest{
			InputFilePath:       loopPath,
			OutputDirectoryPath: xoptional.New(outDir),
			Target:              models.StaticWallpaperTargetAll,
			FrameTimeS:          0.5,
			MacbookWidth:        640,
			MacbookHeight:       400,
			PhoneWidth:          270,
			PhoneHeight:         585,
			PhoneFitMode:        models.PhoneFitModeBlurFill,
		})
		require.NoError(t, err)
		require.Len(t, res.Items, 2)
		macInfo, err := svc.Probe(ctx, res.Items[0].FilePath)
		require.NoError(t, err)
		require.Equal(t, 640, macInfo.Video.Value().Width)
		require.Equal(t, 400, macInfo.Video.Value().Height)
		phoneInfo, err := svc.Probe(ctx, res.Items[1].FilePath)
		require.NoError(t, err)
		require.Equal(t, 270, phoneInfo.Video.Value().Width)
		require.Equal(t, 585, phoneInfo.Video.Value().Height)
	})
	t.Run("macos-app compiles universal signed app bundle and zip", func(t *testing.T) {
		if runtime.GOOS != "darwin" {
			t.Skip("macos-app test requires macOS")
		}
		_, err := exec.LookPath("swiftc")
		if err != nil {
			t.Skip("swiftc not installed")
		}
		wallMov := filepath.Join(dir, "wall.mov")
		appOut := filepath.Join(dir, "TestWall.app")
		res, err := svc.MacosApp(ctx, models.MacosAppRequest{
			InputFilePath: wallMov,
			OutputAppPath: xoptional.New(appOut),
			AppName:       "TestWall",
			BundleId:      "io.deimvis.svt.testwall",
			IsCreatingZip: true,
			Encode:        fastEncodeOptions(),
		})
		require.NoError(t, err)
		require.Equal(t, appOut, res.AppPath)
		require.NotEmpty(t, res.Architectures)
		_, err = os.Stat(filepath.Join(appOut, "Contents", "MacOS", "TestWall"))
		require.NoError(t, err)
		_, err = os.Stat(filepath.Join(appOut, "Contents", "Resources", "wallpaper.mov"))
		require.NoError(t, err)
		_, err = os.Stat(res.ZipFilePath)
		require.NoError(t, err)
		_, err = client.RunCommand(ctx, "codesign", []string{"--verify", "--deep", "--strict", appOut})
		require.NoError(t, err)
	})
}
