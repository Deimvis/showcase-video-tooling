package pipeline

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type StaticWallpaperJob struct {
	Target     models.StaticWallpaperTarget
	OutputPath string
	Width      int
	Height     int
	FfmpegArgs []string
}

type StaticWallpaperPlan struct {
	InputFilePath string
	FrameTimeS    float64
	Jobs          []StaticWallpaperJob
}

func PlanStaticWallpaper(req models.StaticWallpaperRequest, info models.MediaInfo) (StaticWallpaperPlan, error) {
	if !info.Video.HasValue() {
		return StaticWallpaperPlan{}, fmt.Errorf("input %s has no video stream", req.InputFilePath)
	}
	video := info.Video.Value()
	if video.DurationS > 0 && req.FrameTimeS > video.DurationS+0.05 {
		return StaticWallpaperPlan{}, fmt.Errorf("frame_time_s %.3f exceeds video duration %.3f", req.FrameTimeS, video.DurationS)
	}

	outDir := filepath.Dir(req.InputFilePath)
	if req.OutputDirectoryPath.HasValue() && req.OutputDirectoryPath.Value() != "" {
		outDir = req.OutputDirectoryPath.Value()
	}
	base := filepath.Base(req.InputFilePath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))

	var jobs []StaticWallpaperJob
	if req.Target == models.StaticWallpaperTargetMacbook || req.Target == models.StaticWallpaperTargetAll {
		outPath := filepath.Join(outDir, stem+"_macbook.png")
		jobs = append(jobs, StaticWallpaperJob{
			Target:     models.StaticWallpaperTargetMacbook,
			OutputPath: outPath,
			Width:      req.MacbookWidth,
			Height:     req.MacbookHeight,
			FfmpegArgs: BuildMacbookStaticArgs(req.InputFilePath, outPath, req.FrameTimeS, req.MacbookWidth, req.MacbookHeight),
		})
	}
	if req.Target == models.StaticWallpaperTargetPhone || req.Target == models.StaticWallpaperTargetAll {
		outPath := filepath.Join(outDir, stem+"_phone.png")
		jobs = append(jobs, StaticWallpaperJob{
			Target:     models.StaticWallpaperTargetPhone,
			OutputPath: outPath,
			Width:      req.PhoneWidth,
			Height:     req.PhoneHeight,
			FfmpegArgs: BuildPhoneStaticArgs(req.InputFilePath, outPath, req.FrameTimeS, req.PhoneWidth, req.PhoneHeight, req.PhoneFitMode),
		})
	}

	return StaticWallpaperPlan{
		InputFilePath: req.InputFilePath,
		FrameTimeS:    req.FrameTimeS,
		Jobs:          jobs,
	}, nil
}

func BuildMacbookStaticArgs(inputPath string, outputPath string, frameTimeS float64, width int, height int) []string {
	vf := fmt.Sprintf(
		"scale=%d:%d:flags=lanczos:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,unsharp=5:5:0.35:5:5:0.0",
		width, height, width, height,
	)
	return []string{
		"-ss", fmt.Sprintf("%.6f", frameTimeS),
		"-i", inputPath,
		"-frames:v", "1",
		"-vf", vf,
		"-update", "1",
		outputPath,
	}
}

func BuildPhoneStaticArgs(inputPath string, outputPath string, frameTimeS float64, width int, height int, fitMode models.PhoneFitMode) []string {
	if fitMode == models.PhoneFitModeCrop {
		vf := fmt.Sprintf(
			"scale=%d:%d:flags=lanczos:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,unsharp=5:5:0.35:5:5:0.0",
			width, height, width, height,
		)
		return []string{
			"-ss", fmt.Sprintf("%.6f", frameTimeS),
			"-i", inputPath,
			"-frames:v", "1",
			"-vf", vf,
			"-update", "1",
			outputPath,
		}
	}
	featherPx := height / 30
	if featherPx < 24 {
		featherPx = 24
	}
	filterComplex := fmt.Sprintf(
		"[0:v]format=rgb24,split=2[b][f];"+
			"[b]scale=%d:%d:flags=lanczos:force_original_aspect_ratio=increase,crop=%d:%d,gblur=sigma=130:steps=2,eq=brightness=-0.16:saturation=1.12,setsar=1[bg];"+
			"[f]scale=%d:-2:flags=lanczos,unsharp=5:5:0.35:5:5:0.0,format=rgba,geq=r='r(X,Y)':g='g(X,Y)':b='b(X,Y)':a='255*min(1,min(Y/%d,(H-Y)/%d))'[fg];"+
			"[bg][fg]overlay=0:(H-h)*0.56:format=auto[out]",
		width, height, width, height,
		width, featherPx, featherPx,
	)
	return []string{
		"-ss", fmt.Sprintf("%.6f", frameTimeS),
		"-i", inputPath,
		"-frames:v", "1",
		"-filter_complex", filterComplex,
		"-map", "[out]",
		"-update", "1",
		outputPath,
	}
}
