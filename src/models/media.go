package models

import (
	"fmt"

	"github.com/Deimvis/go-ext/go1.25/xoptional"
)

type ColorProfile struct {
	Range     string `json:"range,omitempty"`
	Space     string `json:"space,omitempty"`
	Transfer  string `json:"transfer,omitempty"`
	Primaries string `json:"primaries,omitempty"`
}

type VideoStream struct {
	CodecName  string       `json:"codec_name"`
	Width      int          `json:"width"`
	Height     int          `json:"height"`
	FrameRate  float64      `json:"frame_rate"`
	FrameCount int          `json:"frame_count"`
	DurationS  float64      `json:"duration_s"`
	Color      ColorProfile `json:"color"`
}

type AudioStream struct {
	CodecName    string  `json:"codec_name"`
	SampleRate   int     `json:"sample_rate"`
	ChannelCount int     `json:"channel_count"`
	DurationS    float64 `json:"duration_s"`
}

type MediaInfo struct {
	FilePath  string                     `json:"file_path"`
	DurationS float64                    `json:"duration_s"`
	SizeBytes int64                      `json:"size_bytes"`
	Video     xoptional.T[VideoStream]   `json:"video"`
	Audio     xoptional.T[AudioStream]   `json:"audio"`
}

type LoopMethod string

const (
	LoopMethodCrossfade LoopMethod = "crossfade"
	LoopMethodPingPong  LoopMethod = "pingpong"
)

type FitMode string

const (
	FitModeSpeedupLast FitMode = "speedup-last"
	FitModeNearestLast FitMode = "nearest-last"
	FitModeUniform     FitMode = "uniform"
)

type StaticWallpaperTarget string

const (
	StaticWallpaperTargetMacbook StaticWallpaperTarget = "macbook"
	StaticWallpaperTargetPhone   StaticWallpaperTarget = "phone"
	StaticWallpaperTargetAll     StaticWallpaperTarget = "all"
)

type PhoneFitMode string

const (
	PhoneFitModeBlurFill PhoneFitMode = "blur-fill"
	PhoneFitModeCrop     PhoneFitMode = "crop"
)

type EncodeOptions struct {
	Crf          int    `json:"crf"`
	Preset       string `json:"preset" validate:"required"`
	AudioBitrate string `json:"audio_bitrate" validate:"required"`
}

func DefaultEncodeOptions() EncodeOptions {
	return EncodeOptions{
		Crf:          16,
		Preset:       "slow",
		AudioBitrate: "192k",
	}
}

func (o *EncodeOptions) ValidateSelf() error {
	if o.Crf < 0 || o.Crf > 51 {
		return fmt.Errorf("crf must be between 0 and 51, got %d", o.Crf)
	}
	return nil
}
