package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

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
