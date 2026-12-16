package pipeline

import (
	"strings"
	"testing"

	"github.com/Deimvis/go-ext/go1.25/xoptional"
	"github.com/stretchr/testify/require"

	"github.com/Deimvis/showcase-video-tooling/src/models"
)

func makeVideoInfo(path string, durationS float64, fps float64, withAudio bool) models.MediaInfo {
	frames := int(durationS * fps)
	info := models.MediaInfo{
		FilePath:  path,
		DurationS: durationS,
		Video: xoptional.New(models.VideoStream{
			CodecName:  "h264",
			Width:      1280,
			Height:     720,
			FrameRate:  fps,
			FrameCount: frames,
			DurationS:  durationS,
		}),
	}
	if withAudio {
		info.Audio = xoptional.New(models.AudioStream{
			CodecName:    "aac",
			SampleRate:   48000,
			ChannelCount: 2,
			DurationS:    durationS,
		})
	}
	return info
}

func makeAudioInfo(path string, durationS float64) models.MediaInfo {
	return models.MediaInfo{
		FilePath:  path,
		DurationS: durationS,
		Audio: xoptional.New(models.AudioStream{
			CodecName:    "mp3",
			SampleRate:   48000,
			ChannelCount: 2,
			DurationS:    durationS,
		}),
	}
}

func TestPlanLoop(t *testing.T) {
	info := makeVideoInfo("clip.mp4", 10.0, 24, true)
	t.Run("crossfade default split", func(t *testing.T) {
		req := models.LoopRequest{
			InputFilePath: "clip.mp4",
			Method:        models.LoopMethodCrossfade,
			CrossfadeS:    0.5,
			RepeatCount:   1,
			Encode:        models.DefaultEncodeOptions(),
		}
		act, err := PlanLoop(req, info)
		require.NoError(t, err)
		require.Equal(t, 120, act.SplitFrame)
		require.Equal(t, 12, act.CrossfadeFrames)
		require.Equal(t, 228, act.CycleFrames)
		require.Equal(t, 228, act.OutputFrames)
		require.InDelta(t, 9.5, act.OutputDurationS, 1e-6)
		require.Equal(t, "clip_loop.mp4", act.OutputFilePath)
		require.True(t, act.IsAudioPresent)
	})
	t.Run("crossfade repeated 6x", func(t *testing.T) {
		req := models.LoopRequest{
			InputFilePath: "clip.mp4",
			Method:        models.LoopMethodCrossfade,
			CrossfadeS:    0.5,
			RepeatCount:   6,
			Encode:        models.DefaultEncodeOptions(),
		}
		act, err := PlanLoop(req, info)
		require.NoError(t, err)
		require.Equal(t, 1368, act.OutputFrames)
		require.InDelta(t, 57.0, act.OutputDurationS, 1e-6)
		require.Equal(t, "clip_loop6.mp4", act.OutputFilePath)
		args := BuildLoopFfmpegArgs(act, req.Encode)
		joined := strings.Join(args, " ")
		require.Contains(t, joined, "loop=loop=5:size=228:start=0")
		require.Contains(t, joined, "aloop=loop=5:size=456000:start=0")
	})
	t.Run("pingpong trims turnaround duplicates", func(t *testing.T) {
		req := models.LoopRequest{
			InputFilePath: "clip.mp4",
			Method:        models.LoopMethodPingPong,
			RepeatCount:   1,
			IsMuted:       true,
			Encode:        models.DefaultEncodeOptions(),
		}
		act, err := PlanLoop(req, info)
		require.NoError(t, err)
		require.Equal(t, 478, act.CycleFrames)
		require.False(t, act.IsAudioPresent)
		args := BuildLoopFfmpegArgs(act, req.Encode)
		require.Contains(t, args, "-an")
	})
	t.Run("crossfade too long for half clip", func(t *testing.T) {
		req := models.LoopRequest{
			InputFilePath: "clip.mp4",
			Method:        models.LoopMethodCrossfade,
			CrossfadeS:    5.0,
			RepeatCount:   1,
			Encode:        models.DefaultEncodeOptions(),
		}
		_, err := PlanLoop(req, info)
		require.Error(t, err)
	})
}

func TestPlanFitAudio(t *testing.T) {
	loopInfo := makeVideoInfo("loop.mp4", 10.0, 24, true)
	t.Run("speedup-last speeds up final looped element", func(t *testing.T) {
		req := models.FitAudioRequest{
			VideoFilePaths: []string{"loop.mp4"},
			AudioFilePath:  "song.mp3",
			FitMode:        models.FitModeSpeedupLast,
			Encode:         models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{loopInfo}, makeAudioInfo("song.mp3", 28.0))
		require.NoError(t, err)
		require.Equal(t, 672, act.OutputFrames)
		require.InDelta(t, 28.0, act.OutputDurationS, 1e-6)
		require.Len(t, act.Segments, 3)
		require.InDelta(t, 1.0, act.Segments[0].SpeedFactor, 1e-6)
		require.InDelta(t, 1.0, act.Segments[1].SpeedFactor, 1e-6)
		require.InDelta(t, 1.25, act.Segments[2].SpeedFactor, 1e-6)
		require.Equal(t, 192, act.Segments[2].OutputFrameCount)
		require.Empty(t, act.Warnings)
		args := BuildFitAudioFfmpegArgs(act, req.Encode)
		joined := strings.Join(args, " ")
		require.Contains(t, joined, "[0:v]split=3[vin_0_0][vin_0_1][vin_0_2]")
	})
	t.Run("speedup-last warns on extreme final speedup", func(t *testing.T) {
		req := models.FitAudioRequest{
			VideoFilePaths: []string{"loop.mp4"},
			AudioFilePath:  "song.mp3",
			FitMode:        models.FitModeSpeedupLast,
			Encode:         models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{loopInfo}, makeAudioInfo("song.mp3", 22.0))
		require.NoError(t, err)
		require.Len(t, act.Segments, 3)
		require.InDelta(t, 5.0, act.Segments[2].SpeedFactor, 1e-6)
		require.NotEmpty(t, act.Warnings)
	})
	t.Run("nearest-last avoids extreme speedup by gently slowing last clip", func(t *testing.T) {
		req := models.FitAudioRequest{
			VideoFilePaths: []string{"loop.mp4"},
			AudioFilePath:  "song.mp3",
			FitMode:        models.FitModeNearestLast,
			Encode:         models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{loopInfo}, makeAudioInfo("song.mp3", 22.0))
		require.NoError(t, err)
		require.Len(t, act.Segments, 2)
		require.InDelta(t, 1.0, act.Segments[0].SpeedFactor, 1e-6)
		require.InDelta(t, 10.0/12.0, act.Segments[1].SpeedFactor, 1e-6)
		require.Empty(t, act.Warnings)
	})
	t.Run("uniform spreads adjustment evenly", func(t *testing.T) {
		req := models.FitAudioRequest{
			VideoFilePaths: []string{"loop.mp4"},
			AudioFilePath:  "song.mp3",
			FitMode:        models.FitModeUniform,
			Encode:         models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{loopInfo}, makeAudioInfo("song.mp3", 28.0))
		require.NoError(t, err)
		require.Len(t, act.Segments, 3)
		totalFrames := 0
		for _, seg := range act.Segments {
			require.InDelta(t, 30.0/28.0, seg.SpeedFactor, 0.02)
			totalFrames += seg.OutputFrameCount
		}
		require.Equal(t, 672, totalFrames)
	})
	t.Run("exact multiple needs zero speedup", func(t *testing.T) {
		req := models.FitAudioRequest{
			VideoFilePaths: []string{"loop.mp4"},
			AudioFilePath:  "song.mp3",
			FitMode:        models.FitModeSpeedupLast,
			Encode:         models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{loopInfo}, makeAudioInfo("song.mp3", 30.0))
		require.NoError(t, err)
		require.Len(t, act.Segments, 3)
		for _, seg := range act.Segments {
			require.InDelta(t, 1.0, seg.SpeedFactor, 1e-6)
		}
	})
	t.Run("audio shorter than one clip speeds up single clip", func(t *testing.T) {
		req := models.FitAudioRequest{
			VideoFilePaths: []string{"loop.mp4"},
			AudioFilePath:  "short.mp3",
			FitMode:        models.FitModeSpeedupLast,
			Encode:         models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{loopInfo}, makeAudioInfo("short.mp3", 5.0))
		require.NoError(t, err)
		require.Len(t, act.Segments, 1)
		require.InDelta(t, 2.0, act.Segments[0].SpeedFactor, 1e-6)
		require.Equal(t, 120, act.Segments[0].OutputFrameCount)
	})
	t.Run("multiple videos cycle round-robin", func(t *testing.T) {
		v1 := makeVideoInfo("a.mp4", 6.0, 24, false)
		v2 := makeVideoInfo("b.mp4", 4.0, 24, false)
		req := models.FitAudioRequest{
			VideoFilePaths: []string{"a.mp4", "b.mp4"},
			AudioFilePath:  "track.mp3",
			FitMode:        models.FitModeSpeedupLast,
			Encode:         models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{v1, v2}, makeAudioInfo("track.mp3", 15.0))
		require.NoError(t, err)
		require.Len(t, act.Segments, 3)
		require.Equal(t, 0, act.Segments[0].VideoIndex)
		require.Equal(t, 1, act.Segments[1].VideoIndex)
		require.Equal(t, 0, act.Segments[2].VideoIndex)
		require.InDelta(t, 6.0/5.0, act.Segments[2].SpeedFactor, 1e-6)
	})
	t.Run("audio start and target duration override", func(t *testing.T) {
		req := models.FitAudioRequest{
			VideoFilePaths:  []string{"loop.mp4"},
			AudioFilePath:   "song.mp3",
			FitMode:         models.FitModeSpeedupLast,
			AudioStartS:     xoptional.New(5.0),
			TargetDurationS: xoptional.New(16.0),
			Encode:          models.DefaultEncodeOptions(),
		}
		act, err := PlanFitAudio(req, []models.MediaInfo{loopInfo}, makeAudioInfo("song.mp3", 40.0))
		require.NoError(t, err)
		require.InDelta(t, 5.0, act.AudioStartS, 1e-6)
		require.InDelta(t, 16.0, act.OutputDurationS, 1e-6)
		require.Len(t, act.Segments, 2)
		require.InDelta(t, 10.0/6.0, act.Segments[1].SpeedFactor, 1e-6)
	})
}

func TestPlanMacosWallpaper(t *testing.T) {
	loopInfo := makeVideoInfo("dir/clip_loop6.mp4", 57.0, 24, true)
	t.Run("default paths and hevc args", func(t *testing.T) {
		req := models.MacosWallpaperRequest{
			InputFilePath:          "dir/clip_loop6.mp4",
			IsWritingInstallScript: true,
			Encode:                 models.EncodeOptions{Crf: 18, Preset: "medium", AudioBitrate: "192k"},
		}
		act, err := PlanMacosWallpaper(req, loopInfo)
		require.NoError(t, err)
		require.Equal(t, "dir/clip_loop6_wallpaper.mov", act.OutputFilePath)
		require.Equal(t, "dir/clip_loop6_wallpaper_install.sh", act.InstallScriptFilePath)
		require.Equal(t, 1280, act.TargetWidth)
		require.Equal(t, 720, act.TargetHeight)
		args := BuildMacosWallpaperFfmpegArgs(act, req.Encode)
		joined := strings.Join(args, " ")
		require.Contains(t, joined, "-an")
		require.Contains(t, joined, "-c:v libx265 -tag:v hvc1")
		require.Contains(t, joined, "-f mov -movflags +faststart")
	})
	t.Run("scales to explicit dimensions and builds install script", func(t *testing.T) {
		req := models.MacosWallpaperRequest{
			InputFilePath:          "dir/clip_loop6.mp4",
			OutputFilePath:         xoptional.New("out/custom.mp4"),
			IsWritingInstallScript: true,
			TargetWidth:            xoptional.New(1920),
			TargetHeight:           xoptional.New(1080),
			Encode:                 models.EncodeOptions{Crf: 18, Preset: "medium", AudioBitrate: "192k"},
		}
		act, err := PlanMacosWallpaper(req, loopInfo)
		require.NoError(t, err)
		require.Equal(t, "out/custom.mov", act.OutputFilePath)
		args := BuildMacosWallpaperFfmpegArgs(act, req.Encode)
		joined := strings.Join(args, " ")
		require.Contains(t, joined, "scale=1920:1080:flags=lanczos")
		script := BuildMacosInstallScript("custom.mov")
		require.Contains(t, script, "com.apple.wallpaper/aerials/videos")
		require.Contains(t, script, "com.apple.idleassetsd/Customer/4KSDR240FPS")
		require.Contains(t, script, "--restore")
	})
}

func TestPlanStaticWallpaper(t *testing.T) {
	info := makeVideoInfo("dir/clip_loop6.mp4", 57.0, 24, true)
	t.Run("all targets produce macbook and phone jobs", func(t *testing.T) {
		req := models.StaticWallpaperRequest{
			InputFilePath: "dir/clip_loop6.mp4",
			Target:        models.StaticWallpaperTargetAll,
			FrameTimeS:    1.5,
			MacbookWidth:  3456,
			MacbookHeight: 2234,
			PhoneWidth:    1290,
			PhoneHeight:   2796,
			PhoneFitMode:  models.PhoneFitModeBlurFill,
		}
		act, err := PlanStaticWallpaper(req, info)
		require.NoError(t, err)
		require.Len(t, act.Jobs, 2)
		require.Equal(t, "dir/clip_loop6_macbook.png", act.Jobs[0].OutputPath)
		require.Equal(t, "dir/clip_loop6_phone.png", act.Jobs[1].OutputPath)
		require.Contains(t, strings.Join(act.Jobs[1].FfmpegArgs, " "), "gblur=sigma=130:steps=2")
	})
	t.Run("frame time past video duration errors", func(t *testing.T) {
		req := models.StaticWallpaperRequest{
			InputFilePath: "dir/clip_loop6.mp4",
			Target:        models.StaticWallpaperTargetMacbook,
			FrameTimeS:    99.0,
			MacbookWidth:  3456,
			MacbookHeight: 2234,
			PhoneWidth:    1290,
			PhoneHeight:   2796,
			PhoneFitMode:  models.PhoneFitModeBlurFill,
		}
		_, err := PlanStaticWallpaper(req, info)
		require.Error(t, err)
	})
}

func TestPlanMacosApp(t *testing.T) {
	t.Run("direct copy when already muted hevc mov", func(t *testing.T) {
		info := makeVideoInfo("dir/wall.mov", 57.0, 24, false)
		v := info.Video.Value()
		v.CodecName = "hevc"
		info.Video.SetValue(v)
		req := models.MacosAppRequest{
			InputFilePath: "dir/wall.mov",
			AppName:       "GigachatNewYear",
			BundleId:      "io.deimvis.svt.newyear",
			IsCreatingZip: true,
			Encode:        models.DefaultEncodeOptions(),
		}
		act, err := PlanMacosApp(req, info)
		require.NoError(t, err)
		require.True(t, act.IsDirectCopy)
		require.Equal(t, "dir/GigachatNewYear.app", act.AppPath)
		require.Equal(t, "dir/GigachatNewYear.zip", act.ZipFilePath)
		plist := BuildMacosAppInfoPlist(act.AppName, act.BundleId, act.ExecName)
		require.Contains(t, plist, "<key>LSUIElement</key>")
		src := BuildMacosAppSwiftSource(act.AppName)
		require.Contains(t, src, "CGWindowLevelForKey(.desktopWindow)")
		require.Contains(t, src, "AVPlayerLooper")
	})
	t.Run("re-encodes when mp4 with audio", func(t *testing.T) {
		info := makeVideoInfo("dir/loop6.mp4", 57.0, 24, true)
		req := models.MacosAppRequest{
			InputFilePath: "dir/loop6.mp4",
			AppName:       "My App",
			BundleId:      "io.deimvis.svt.myapp",
			Encode:        models.DefaultEncodeOptions(),
		}
		act, err := PlanMacosApp(req, info)
		require.NoError(t, err)
		require.False(t, act.IsDirectCopy)
		require.Equal(t, "MyApp", act.ExecName)
	})
}
