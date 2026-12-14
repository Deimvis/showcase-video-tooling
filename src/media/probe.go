package media

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Deimvis/go-ext/go1.25/xoptional"

	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type ffprobeOutput struct {
	Streams []ffprobeStream `json:"streams"`
	Format  ffprobeFormat   `json:"format"`
}

type ffprobeStream struct {
	CodecType      string `json:"codec_type"`
	CodecName      string `json:"codec_name"`
	Width          int    `json:"width"`
	Height         int    `json:"height"`
	AvgFrameRate   string `json:"avg_frame_rate"`
	RFrameRate     string `json:"r_frame_rate"`
	NbFrames       string `json:"nb_frames"`
	Duration       string `json:"duration"`
	SampleRate     string `json:"sample_rate"`
	Channels       int    `json:"channels"`
	ColorRange     string `json:"color_range"`
	ColorSpace     string `json:"color_space"`
	ColorTransfer  string `json:"color_transfer"`
	ColorPrimaries string `json:"color_primaries"`
}

type ffprobeFormat struct {
	Duration string `json:"duration"`
	Size     string `json:"size"`
}

func ParseProbeJson(filePath string, raw []byte) (models.MediaInfo, error) {
	var parsed ffprobeOutput
	err := json.Unmarshal(raw, &parsed)
	if err != nil {
		return models.MediaInfo{}, fmt.Errorf("unmarshal json: %w", err)
	}
	formatDurationS, err := parseOptionalFloat(parsed.Format.Duration)
	if err != nil {
		return models.MediaInfo{}, fmt.Errorf("parse format duration: %w", err)
	}
	sizeBytes, err := parseOptionalInt64(parsed.Format.Size)
	if err != nil {
		return models.MediaInfo{}, fmt.Errorf("parse format size: %w", err)
	}
	info := models.MediaInfo{
		FilePath:  filePath,
		DurationS: formatDurationS,
		SizeBytes: sizeBytes,
	}
	for _, stream := range parsed.Streams {
		switch stream.CodecType {
		case "video":
			if info.Video.HasValue() {
				continue
			}
			videoStream, err := parseVideoStream(stream, formatDurationS)
			if err != nil {
				return models.MediaInfo{}, err
			}
			info.Video.SetValue(videoStream)
		case "audio":
			if info.Audio.HasValue() {
				continue
			}
			audioStream, err := parseAudioStream(stream, formatDurationS)
			if err != nil {
				return models.MediaInfo{}, err
			}
			info.Audio.SetValue(audioStream)
		}
	}
	if info.DurationS <= 0 {
		if info.Video.HasValue() {
			info.DurationS = info.Video.Value().DurationS
		} else if info.Audio.HasValue() {
			info.DurationS = info.Audio.Value().DurationS
		}
	}
	return info, nil
}

func parseVideoStream(stream ffprobeStream, fallbackDurationS float64) (models.VideoStream, error) {
	frameRate, err := parseFrameRate(stream.AvgFrameRate, stream.RFrameRate)
	if err != nil {
		return models.VideoStream{}, fmt.Errorf("parse video frame rate: %w", err)
	}
	durationS, err := parseOptionalFloat(stream.Duration)
	if err != nil {
		return models.VideoStream{}, fmt.Errorf("parse video duration: %w", err)
	}
	if durationS <= 0 {
		durationS = fallbackDurationS
	}
	frameCount64, err := parseOptionalInt64(stream.NbFrames)
	if err != nil {
		return models.VideoStream{}, fmt.Errorf("parse video frame count: %w", err)
	}
	frameCount := int(frameCount64)
	if frameCount <= 0 && frameRate > 0 && durationS > 0 {
		frameCount = int(math.Round(durationS * frameRate))
	}
	if durationS <= 0 && frameCount > 0 && frameRate > 0 {
		durationS = float64(frameCount) / frameRate
	}
	return models.VideoStream{
		CodecName:  stream.CodecName,
		Width:      stream.Width,
		Height:     stream.Height,
		FrameRate:  frameRate,
		FrameCount: frameCount,
		DurationS:  durationS,
		Color: models.ColorProfile{
			Range:     cleanColorTag(stream.ColorRange),
			Space:     cleanColorTag(stream.ColorSpace),
			Transfer:  cleanColorTag(stream.ColorTransfer),
			Primaries: cleanColorTag(stream.ColorPrimaries),
		},
	}, nil
}

func parseAudioStream(stream ffprobeStream, fallbackDurationS float64) (models.AudioStream, error) {
	sampleRate64, err := parseOptionalInt64(stream.SampleRate)
	if err != nil {
		return models.AudioStream{}, fmt.Errorf("parse audio sample rate: %w", err)
	}
	durationS, err := parseOptionalFloat(stream.Duration)
	if err != nil {
		return models.AudioStream{}, fmt.Errorf("parse audio duration: %w", err)
	}
	if durationS <= 0 {
		durationS = fallbackDurationS
	}
	return models.AudioStream{
		CodecName:    stream.CodecName,
		SampleRate:   int(sampleRate64),
		ChannelCount: stream.Channels,
		DurationS:    durationS,
	}, nil
}

func parseFrameRate(avgRaw string, rRaw string) (float64, error) {
	fps, ok, err := parseRational(avgRaw)
	if err != nil {
		return 0, err
	}
	if ok && fps > 0 {
		return fps, nil
	}
	fps, ok, err = parseRational(rRaw)
	if err != nil {
		return 0, err
	}
	if ok && fps > 0 {
		return fps, nil
	}
	return 0, nil
}

func parseRational(raw string) (float64, bool, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "N/A" || trimmed == "0/0" {
		return 0, false, nil
	}
	parts := strings.Split(trimmed, "/")
	if len(parts) == 1 {
		v, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			return 0, false, err
		}
		return v, true, nil
	}
	if len(parts) != 2 {
		return 0, false, fmt.Errorf("invalid rational %q", raw)
	}
	num, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, false, err
	}
	den, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return 0, false, err
	}
	if den == 0 {
		return 0, false, nil
	}
	return num / den, true, nil
}

func parseOptionalFloat(raw string) (float64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "N/A" {
		return 0, nil
	}
	return strconv.ParseFloat(trimmed, 64)
}

func parseOptionalInt64(raw string) (int64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "N/A" {
		return 0, nil
	}
	return strconv.ParseInt(trimmed, 10, 64)
}

func cleanColorTag(tag string) string {
	trimmed := strings.TrimSpace(tag)
	if trimmed == "" || trimmed == "unknown" || trimmed == "N/A" {
		return ""
	}
	return trimmed
}

func ColorMetadataArgs(color models.ColorProfile) []string {
	var args []string
	if color.Range != "" {
		args = append(args, "-color_range", color.Range)
	}
	if color.Space != "" {
		args = append(args, "-colorspace", color.Space)
	}
	if color.Transfer != "" {
		args = append(args, "-color_trc", color.Transfer)
	}
	if color.Primaries != "" {
		args = append(args, "-color_primaries", color.Primaries)
	}
	return args
}

func FormatFrameRate(fps float64) string {
	rounded := math.Round(fps)
	if math.Abs(fps-rounded) < 1e-4 {
		return strconv.Itoa(int(rounded))
	}
	return strconv.FormatFloat(fps, 'f', 6, 64)
}

func ResolveOutputFilePath(output xoptional.T[string], inputPath string, suffix string) string {
	if output.HasValue() {
		v := output.Value()
		if v != "" {
			return v
		}
	}
	dotIdx := strings.LastIndex(inputPath, ".")
	slashIdx := strings.LastIndex(inputPath, "/")
	if dotIdx <= slashIdx {
		return inputPath + suffix + ".mp4"
	}
	return inputPath[:dotIdx] + suffix + inputPath[dotIdx:]
}
