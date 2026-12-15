package pipeline

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/Deimvis/showcase-video-tooling/src/media"
	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type Service struct {
	mediaClient *media.Client
}

func NewService(mediaClient *media.Client) *Service {
	return &Service{mediaClient: mediaClient}
}

func (s *Service) Probe(ctx context.Context, filePath string) (models.MediaInfo, error) {
	return s.mediaClient.Probe(ctx, filePath)
}

func (s *Service) Loop(ctx context.Context, req models.LoopRequest) (models.LoopResult, error) {
	err := models.Validate(&req)
	if err != nil {
		return models.LoopResult{}, fmt.Errorf("validate loop request: %w", err)
	}
	info, err := s.mediaClient.Probe(ctx, req.InputFilePath)
	if err != nil {
		return models.LoopResult{}, err
	}
	plan, err := PlanLoop(req, info)
	if err != nil {
		return models.LoopResult{}, err
	}
	args := BuildLoopFfmpegArgs(plan, req.Encode)
	err = s.mediaClient.RunFfmpeg(ctx, args)
	if err != nil {
		return models.LoopResult{}, fmt.Errorf("render loop video: %w", err)
	}
	return models.LoopResult{
		InputFilePath:   plan.InputFilePath,
		OutputFilePath:  plan.OutputFilePath,
		Method:          plan.Method,
		CycleDurationS:  plan.CycleDurationS,
		OutputDurationS: plan.OutputDurationS,
		RepeatCount:     plan.RepeatCount,
		FrameCount:      plan.OutputFrames,
		FrameRate:       plan.FrameRate,
		IsAudioPresent:  plan.IsAudioPresent,
	}, nil
}

func (s *Service) Repeat(ctx context.Context, req models.RepeatRequest) (models.RepeatResult, error) {
	err := models.Validate(&req)
	if err != nil {
		return models.RepeatResult{}, fmt.Errorf("validate repeat request: %w", err)
	}
	infos := make([]models.MediaInfo, 0, len(req.InputFilePaths))
	for _, path := range req.InputFilePaths {
		info, err := s.mediaClient.Probe(ctx, path)
		if err != nil {
			return models.RepeatResult{}, err
		}
		infos = append(infos, info)
	}
	plan, err := PlanRepeat(req, infos)
	if err != nil {
		return models.RepeatResult{}, err
	}
	args := BuildRepeatFfmpegArgs(plan, req.Encode)
	err = s.mediaClient.RunFfmpeg(ctx, args)
	if err != nil {
		return models.RepeatResult{}, fmt.Errorf("render repeated video: %w", err)
	}
	return models.RepeatResult{
		InputFilePaths:  req.InputFilePaths,
		OutputFilePath:  plan.OutputFilePath,
		RepeatCount:     plan.RepeatCount,
		OutputDurationS: plan.OutputDurationS,
		FrameCount:      plan.OutputFrames,
		FrameRate:       plan.TargetFrameRate,
		IsAudioPresent:  plan.IsAudioPresent,
	}, nil
}

func (s *Service) FitAudio(ctx context.Context, req models.FitAudioRequest) (models.FitAudioResult, error) {
	err := models.Validate(&req)
	if err != nil {
		return models.FitAudioResult{}, fmt.Errorf("validate fit-audio request: %w", err)
	}
	videoInfos := make([]models.MediaInfo, 0, len(req.VideoFilePaths))
	for _, path := range req.VideoFilePaths {
		info, err := s.mediaClient.Probe(ctx, path)
		if err != nil {
			return models.FitAudioResult{}, err
		}
		videoInfos = append(videoInfos, info)
	}
	audioInfo, err := s.mediaClient.Probe(ctx, req.AudioFilePath)
	if err != nil {
		return models.FitAudioResult{}, err
	}
	plan, err := PlanFitAudio(req, videoInfos, audioInfo)
	if err != nil {
		return models.FitAudioResult{}, err
	}
	args := BuildFitAudioFfmpegArgs(plan, req.Encode)
	err = s.mediaClient.RunFfmpeg(ctx, args)
	if err != nil {
		return models.FitAudioResult{}, fmt.Errorf("render fit-audio video: %w", err)
	}
	return models.FitAudioResult{
		VideoFilePaths:  req.VideoFilePaths,
		AudioFilePath:   plan.AudioFilePath,
		OutputFilePath:  plan.OutputFilePath,
		FitMode:         plan.FitMode,
		TargetDurationS: plan.TargetDurationS,
		OutputDurationS: plan.OutputDurationS,
		FrameCount:      plan.OutputFrames,
		FrameRate:       plan.TargetFrameRate,
		Segments:        plan.Segments,
		Warnings:        plan.Warnings,
	}, nil
}

func (s *Service) MacosWallpaper(ctx context.Context, req models.MacosWallpaperRequest) (models.MacosWallpaperResult, error) {
	err := models.Validate(&req)
	if err != nil {
		return models.MacosWallpaperResult{}, fmt.Errorf("validate macos-wallpaper request: %w", err)
	}
	info, err := s.mediaClient.Probe(ctx, req.InputFilePath)
	if err != nil {
		return models.MacosWallpaperResult{}, err
	}
	plan, err := PlanMacosWallpaper(req, info)
	if err != nil {
		return models.MacosWallpaperResult{}, err
	}
	args := BuildMacosWallpaperFfmpegArgs(plan, req.Encode)
	err = s.mediaClient.RunFfmpeg(ctx, args)
	if err != nil {
		return models.MacosWallpaperResult{}, fmt.Errorf("render macos wallpaper mov: %w", err)
	}
	if plan.IsWritingInstallScript {
		scriptContent := BuildMacosInstallScript(filepath.Base(plan.OutputFilePath))
		err = os.WriteFile(plan.InstallScriptFilePath, []byte(scriptContent), 0o755)
		if err != nil {
			return models.MacosWallpaperResult{}, fmt.Errorf("write install script: %w", err)
		}
	}
	return models.MacosWallpaperResult{
		InputFilePath:         plan.InputFilePath,
		OutputFilePath:        plan.OutputFilePath,
		InstallScriptFilePath: plan.InstallScriptFilePath,
		Width:                 plan.TargetWidth,
		Height:                plan.TargetHeight,
		DurationS:             plan.DurationS,
		FrameCount:            plan.FrameCount,
		FrameRate:             plan.FrameRate,
		CodecName:             "hevc",
	}, nil
}

func (s *Service) StaticWallpaper(ctx context.Context, req models.StaticWallpaperRequest) (models.StaticWallpaperResult, error) {
	err := models.Validate(&req)
	if err != nil {
		return models.StaticWallpaperResult{}, fmt.Errorf("validate static-wallpaper request: %w", err)
	}
	info, err := s.mediaClient.Probe(ctx, req.InputFilePath)
	if err != nil {
		return models.StaticWallpaperResult{}, err
	}
	plan, err := PlanStaticWallpaper(req, info)
	if err != nil {
		return models.StaticWallpaperResult{}, err
	}
	items := make([]models.StaticWallpaperItem, 0, len(plan.Jobs))
	for _, job := range plan.Jobs {
		err = os.MkdirAll(filepath.Dir(job.OutputPath), 0o755)
		if err != nil {
			return models.StaticWallpaperResult{}, fmt.Errorf("create output directory: %w", err)
		}
		err = s.mediaClient.RunFfmpeg(ctx, job.FfmpegArgs)
		if err != nil {
			return models.StaticWallpaperResult{}, fmt.Errorf("render %s static wallpaper: %w", job.Target, err)
		}
		items = append(items, models.StaticWallpaperItem{
			Target:   job.Target,
			FilePath: job.OutputPath,
			Width:    job.Width,
			Height:   job.Height,
		})
	}
	return models.StaticWallpaperResult{
		InputFilePath: plan.InputFilePath,
		FrameTimeS:    plan.FrameTimeS,
		Items:         items,
	}, nil
}

func (s *Service) MacosApp(ctx context.Context, req models.MacosAppRequest) (models.MacosAppResult, error) {
	if runtime.GOOS != "darwin" {
		return models.MacosAppResult{}, fmt.Errorf("macos-app requires macOS with swiftc installed")
	}
	err := models.Validate(&req)
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("validate macos-app request: %w", err)
	}
	info, err := s.mediaClient.Probe(ctx, req.InputFilePath)
	if err != nil {
		return models.MacosAppResult{}, err
	}
	plan, err := PlanMacosApp(req, info)
	if err != nil {
		return models.MacosAppResult{}, err
	}

	tmpDir, err := os.MkdirTemp("", "svt-macos-app-*")
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("create temp build dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	swiftSrcPath := filepath.Join(tmpDir, "main.swift")
	err = os.WriteFile(swiftSrcPath, []byte(BuildMacosAppSwiftSource(plan.AppName)), 0o600)
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("write swift source: %w", err)
	}

	binPath := filepath.Join(tmpDir, plan.ExecName)
	archs, err := s.compileSwiftBinary(ctx, swiftSrcPath, binPath, tmpDir)
	if err != nil {
		return models.MacosAppResult{}, err
	}

	err = os.RemoveAll(plan.AppPath)
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("clean existing app bundle: %w", err)
	}
	macOSDir := filepath.Join(plan.AppPath, "Contents", "MacOS")
	resDir := filepath.Join(plan.AppPath, "Contents", "Resources")
	err = os.MkdirAll(macOSDir, 0o755)
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("create MacOS bundle dir: %w", err)
	}
	err = os.MkdirAll(resDir, 0o755)
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("create Resources bundle dir: %w", err)
	}

	execDst := filepath.Join(macOSDir, plan.ExecName)
	err = copyFile(binPath, execDst, 0o755)
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("install app binary: %w", err)
	}

	plistPath := filepath.Join(plan.AppPath, "Contents", "Info.plist")
	plist := BuildMacosAppInfoPlist(plan.AppName, plan.BundleId, plan.ExecName)
	err = os.WriteFile(plistPath, []byte(plist), 0o644)
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("write Info.plist: %w", err)
	}

	movDst := filepath.Join(resDir, "wallpaper.mov")
	if plan.IsDirectCopy {
		err = copyFile(plan.InputFilePath, movDst, 0o644)
		if err != nil {
			return models.MacosAppResult{}, fmt.Errorf("copy wallpaper mov into bundle: %w", err)
		}
	} else {
		movPlan := MacosWallpaperPlan{
			InputFilePath:  plan.InputFilePath,
			OutputFilePath: movDst,
			SourceWidth:    plan.SourceWidth,
			SourceHeight:   plan.SourceHeight,
			TargetWidth:    plan.TargetWidth,
			TargetHeight:   plan.TargetHeight,
			FrameRate:      plan.FrameRate,
			FrameCount:     plan.FrameCount,
			DurationS:      plan.DurationS,
		}
		err = s.mediaClient.RunFfmpeg(ctx, BuildMacosWallpaperFfmpegArgs(movPlan, req.Encode))
		if err != nil {
			return models.MacosAppResult{}, fmt.Errorf("encode wallpaper mov for bundle: %w", err)
		}
	}

	_, err = s.mediaClient.RunCommand(ctx, "codesign", []string{"--force", "--deep", "--sign", "-", plan.AppPath})
	if err != nil {
		return models.MacosAppResult{}, fmt.Errorf("ad-hoc codesign app bundle: %w", err)
	}

	if plan.IsCreatingZip {
		err = os.RemoveAll(plan.ZipFilePath)
		if err != nil {
			return models.MacosAppResult{}, fmt.Errorf("clean existing zip: %w", err)
		}
		_, err = s.mediaClient.RunCommand(ctx, "ditto", []string{"-c", "-k", "--sequesterRsrc", "--keepParent", plan.AppPath, plan.ZipFilePath})
		if err != nil {
			return models.MacosAppResult{}, fmt.Errorf("create distributable zip: %w", err)
		}
	}

	return models.MacosAppResult{
		InputFilePath: plan.InputFilePath,
		AppPath:       plan.AppPath,
		ZipFilePath:   plan.ZipFilePath,
		AppName:       plan.AppName,
		BundleId:      plan.BundleId,
		Architectures: archs,
		Width:         plan.TargetWidth,
		Height:        plan.TargetHeight,
		DurationS:     plan.DurationS,
	}, nil
}

func (s *Service) compileSwiftBinary(ctx context.Context, srcPath string, outPath string, tmpDir string) ([]string, error) {
	armBin := filepath.Join(tmpDir, "bin_arm64")
	x86Bin := filepath.Join(tmpDir, "bin_x86_64")
	commonFlags := []string{"-O", "-framework", "AppKit", "-framework", "AVFoundation", "-framework", "CoreGraphics"}

	armArgs := append([]string{"-target", "arm64-apple-macosx13.0"}, commonFlags...)
	armArgs = append(armArgs, srcPath, "-o", armBin)
	_, armErr := s.mediaClient.RunCommand(ctx, "swiftc", armArgs)

	x86Args := append([]string{"-target", "x86_64-apple-macosx13.0"}, commonFlags...)
	x86Args = append(x86Args, srcPath, "-o", x86Bin)
	_, x86Err := s.mediaClient.RunCommand(ctx, "swiftc", x86Args)

	if armErr == nil && x86Err == nil {
		_, err := s.mediaClient.RunCommand(ctx, "lipo", []string{"-create", armBin, x86Bin, "-output", outPath})
		if err != nil {
			return nil, fmt.Errorf("combine universal binary: %w", err)
		}
		return []string{"arm64", "x86_64"}, nil
	}
	if armErr == nil {
		err := copyFile(armBin, outPath, 0o755)
		if err != nil {
			return nil, err
		}
		return []string{"arm64"}, nil
	}
	if x86Err == nil {
		err := copyFile(x86Bin, outPath, 0o755)
		if err != nil {
			return nil, err
		}
		return []string{"x86_64"}, nil
	}
	return nil, fmt.Errorf("compile swift wallpaper app: arm64=%v; x86_64=%v", armErr, x86Err)
}

func copyFile(src string, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}
