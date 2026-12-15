package models

import (
	"errors"
	"fmt"

	"github.com/Deimvis-go/valid"
	"github.com/Deimvis/go-ext/go1.25/xoptional"
	"github.com/go-playground/validator/v10"
)

var structValidator = validator.New()

func Validate(v any) error {
	return valid.XDeep(structValidator, v)
}

type LoopRequest struct {
	InputFilePath  string               `json:"input_file_path" validate:"required"`
	OutputFilePath xoptional.T[string]  `json:"output_file_path"`
	Method         LoopMethod           `json:"method" validate:"required"`
	CrossfadeS     float64              `json:"crossfade_s"`
	SplitS         xoptional.T[float64] `json:"split_s"`
	RepeatCount    int                  `json:"repeat_count"`
	IsMuted        bool                 `json:"is_muted"`
	Encode         EncodeOptions        `json:"encode"`
}

func (r *LoopRequest) ValidateSelf() error {
	switch r.Method {
	case LoopMethodCrossfade, LoopMethodPingPong:
	default:
		return fmt.Errorf("method must be %q or %q, got %q", LoopMethodCrossfade, LoopMethodPingPong, r.Method)
	}
	if r.RepeatCount < 1 {
		return fmt.Errorf("repeat_count must be at least 1, got %d", r.RepeatCount)
	}
	if r.Method == LoopMethodCrossfade {
		if r.CrossfadeS <= 0 {
			return fmt.Errorf("crossfade_s must be positive for crossfade method, got %g", r.CrossfadeS)
		}
		if r.SplitS.HasValue() {
			splitS := r.SplitS.Value()
			if splitS <= 0 {
				return fmt.Errorf("split_s must be positive, got %g", splitS)
			}
		}
	}
	return nil
}

type RepeatRequest struct {
	InputFilePaths []string            `json:"input_file_paths" validate:"required,min=1"`
	OutputFilePath xoptional.T[string] `json:"output_file_path"`
	RepeatCount    int                 `json:"repeat_count"`
	IsMuted        bool                `json:"is_muted"`
	Encode         EncodeOptions       `json:"encode"`
}

func (r *RepeatRequest) ValidateSelf() error {
	for i, path := range r.InputFilePaths {
		if path == "" {
			return fmt.Errorf("input_file_paths[%d] must not be empty", i)
		}
	}
	if r.RepeatCount < 1 {
		return fmt.Errorf("repeat_count must be at least 1, got %d", r.RepeatCount)
	}
	return nil
}

type FitAudioRequest struct {
	VideoFilePaths  []string             `json:"video_file_paths" validate:"required,min=1"`
	AudioFilePath   string               `json:"audio_file_path" validate:"required"`
	OutputFilePath  xoptional.T[string]  `json:"output_file_path"`
	FitMode         FitMode              `json:"fit_mode" validate:"required"`
	AudioStartS     xoptional.T[float64] `json:"audio_start_s"`
	TargetDurationS xoptional.T[float64] `json:"target_duration_s"`
	AudioFadeOutS   float64              `json:"audio_fade_out_s"`
	Encode          EncodeOptions        `json:"encode"`
}

func (r *FitAudioRequest) ValidateSelf() error {
	for i, path := range r.VideoFilePaths {
		if path == "" {
			return fmt.Errorf("video_file_paths[%d] must not be empty", i)
		}
	}
	switch r.FitMode {
	case FitModeSpeedupLast, FitModeNearestLast, FitModeUniform:
	default:
		return fmt.Errorf("fit_mode must be one of %q, %q or %q, got %q", FitModeSpeedupLast, FitModeNearestLast, FitModeUniform, r.FitMode)
	}
	if r.AudioStartS.HasValue() {
		startS := r.AudioStartS.Value()
		if startS < 0 {
			return fmt.Errorf("audio_start_s must be non-negative, got %g", startS)
		}
	}
	if r.TargetDurationS.HasValue() {
		targetS := r.TargetDurationS.Value()
		if targetS <= 0 {
			return fmt.Errorf("target_duration_s must be positive, got %g", targetS)
		}
	}
	if r.AudioFadeOutS < 0 {
		return errors.New("audio_fade_out_s must be non-negative")
	}
	return nil
}

type MacosWallpaperRequest struct {
	InputFilePath          string              `json:"input_file_path" validate:"required"`
	OutputFilePath         xoptional.T[string] `json:"output_file_path"`
	InstallScriptFilePath  xoptional.T[string] `json:"install_script_file_path"`
	IsWritingInstallScript bool                `json:"is_writing_install_script"`
	TargetWidth            xoptional.T[int]    `json:"target_width"`
	TargetHeight           xoptional.T[int]    `json:"target_height"`
	Encode                 EncodeOptions       `json:"encode"`
}

func (r *MacosWallpaperRequest) ValidateSelf() error {
	if r.TargetWidth.HasValue() != r.TargetHeight.HasValue() {
		return errors.New("target_width and target_height must be set together")
	}
	if r.TargetWidth.HasValue() {
		w := r.TargetWidth.Value()
		h := r.TargetHeight.Value()
		if w < 2 || w%2 != 0 {
			return fmt.Errorf("target_width must be an even integer >= 2, got %d", w)
		}
		if h < 2 || h%2 != 0 {
			return fmt.Errorf("target_height must be an even integer >= 2, got %d", h)
		}
	}
	return nil
}

type StaticWallpaperRequest struct {
	InputFilePath       string                `json:"input_file_path" validate:"required"`
	OutputDirectoryPath xoptional.T[string]   `json:"output_directory_path"`
	Target              StaticWallpaperTarget `json:"target" validate:"required"`
	FrameTimeS          float64               `json:"frame_time_s"`
	MacbookWidth        int                   `json:"macbook_width"`
	MacbookHeight       int                   `json:"macbook_height"`
	PhoneWidth          int                   `json:"phone_width"`
	PhoneHeight         int                   `json:"phone_height"`
	PhoneFitMode        PhoneFitMode          `json:"phone_fit_mode" validate:"required"`
}

func (r *StaticWallpaperRequest) ValidateSelf() error {
	switch r.Target {
	case StaticWallpaperTargetMacbook, StaticWallpaperTargetPhone, StaticWallpaperTargetAll:
	default:
		return fmt.Errorf("target must be one of %q, %q or %q, got %q", StaticWallpaperTargetMacbook, StaticWallpaperTargetPhone, StaticWallpaperTargetAll, r.Target)
	}
	switch r.PhoneFitMode {
	case PhoneFitModeBlurFill, PhoneFitModeCrop:
	default:
		return fmt.Errorf("phone_fit_mode must be %q or %q, got %q", PhoneFitModeBlurFill, PhoneFitModeCrop, r.PhoneFitMode)
	}
	if r.FrameTimeS < 0 {
		return fmt.Errorf("frame_time_s must be non-negative, got %g", r.FrameTimeS)
	}
	if r.MacbookWidth < 2 || r.MacbookHeight < 2 {
		return fmt.Errorf("macbook dimensions must be >= 2, got %dx%d", r.MacbookWidth, r.MacbookHeight)
	}
	if r.PhoneWidth < 2 || r.PhoneHeight < 2 {
		return fmt.Errorf("phone dimensions must be >= 2, got %dx%d", r.PhoneWidth, r.PhoneHeight)
	}
	return nil
}

type MacosAppRequest struct {
	InputFilePath string              `json:"input_file_path" validate:"required"`
	OutputAppPath xoptional.T[string] `json:"output_app_path"`
	AppName       string              `json:"app_name" validate:"required"`
	BundleId      string              `json:"bundle_id" validate:"required"`
	TargetWidth   xoptional.T[int]    `json:"target_width"`
	TargetHeight  xoptional.T[int]    `json:"target_height"`
	IsCreatingZip bool                `json:"is_creating_zip"`
	Encode        EncodeOptions       `json:"encode"`
}

func (r *MacosAppRequest) ValidateSelf() error {
	if r.TargetWidth.HasValue() != r.TargetHeight.HasValue() {
		return errors.New("target_width and target_height must be set together")
	}
	if r.TargetWidth.HasValue() {
		w := r.TargetWidth.Value()
		h := r.TargetHeight.Value()
		if w < 2 || w%2 != 0 {
			return fmt.Errorf("target_width must be an even integer >= 2, got %d", w)
		}
		if h < 2 || h%2 != 0 {
			return fmt.Errorf("target_height must be an even integer >= 2, got %d", h)
		}
	}
	return nil
}
