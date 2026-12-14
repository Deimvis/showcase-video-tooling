package pipeline

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Deimvis/go-ext/go1.25/xoptional"

	"github.com/Deimvis/showcase-video-tooling/src/media"
	"github.com/Deimvis/showcase-video-tooling/src/models"
)

const (
	highSpeedWarningThreshold = 2.5
	lowSpeedWarningThreshold  = 0.5
)

type FitVideoInput struct {
	FilePath   string
	Width      int
	Height     int
	FrameRate  float64
	FrameCount int
	DurationS  float64
}

type FitAudioPlan struct {
	Videos          []FitVideoInput
	AudioFilePath   string
	OutputFilePath  string
	FitMode         models.FitMode
	AudioStartS     float64
	AudioFadeOutS   float64
	AudioSampleRate int
	TargetWidth     int
	TargetHeight    int
	TargetFrameRate float64
	TargetDurationS float64
	OutputFrames    int
	OutputDurationS float64
	Segments        []models.FitSegmentPlan
	Warnings        []string
	Color           models.ColorProfile
}

func PlanFitAudio(req models.FitAudioRequest, videoInfos []models.MediaInfo, audioInfo models.MediaInfo) (FitAudioPlan, error) {
	if len(videoInfos) == 0 {
		return FitAudioPlan{}, fmt.Errorf("at least one video input is required")
	}
	if !audioInfo.Audio.HasValue() {
		return FitAudioPlan{}, fmt.Errorf("audio input %s has no audio stream", req.AudioFilePath)
	}
	audioStream := audioInfo.Audio.Value()
	audioDurationS := audioStream.DurationS
	if audioDurationS <= 0 {
		audioDurationS = audioInfo.DurationS
	}
	if audioDurationS <= 0 {
		return FitAudioPlan{}, fmt.Errorf("audio input %s has invalid duration %g", req.AudioFilePath, audioDurationS)
	}

	audioStartS := xoptional.ValueOr(req.AudioStartS, 0.0)
	if audioStartS >= audioDurationS {
		return FitAudioPlan{}, fmt.Errorf("audio_start_s %.3f is at or beyond audio duration %.3f", audioStartS, audioDurationS)
	}
	availableAudioS := audioDurationS - audioStartS
	targetDurationS := availableAudioS
	if req.TargetDurationS.HasValue() {
		targetDurationS = req.TargetDurationS.Value()
		if targetDurationS > availableAudioS+0.05 {
			return FitAudioPlan{}, fmt.Errorf("target_duration_s %.3f exceeds available audio %.3f", targetDurationS, availableAudioS)
		}
	}

	if !videoInfos[0].Video.HasValue() {
		return FitAudioPlan{}, fmt.Errorf("video input %s has no video stream", videoInfos[0].FilePath)
	}
	firstVideo := videoInfos[0].Video.Value()
	if firstVideo.FrameRate <= 0 || firstVideo.FrameCount <= 0 {
		return FitAudioPlan{}, fmt.Errorf("video input %s has invalid stream metadata", videoInfos[0].FilePath)
	}

	videos := make([]FitVideoInput, 0, len(videoInfos))
	for _, info := range videoInfos {
		if !info.Video.HasValue() {
			return FitAudioPlan{}, fmt.Errorf("video input %s has no video stream", info.FilePath)
		}
		v := info.Video.Value()
		if v.FrameRate <= 0 || v.FrameCount <= 0 || v.DurationS <= 0 {
			return FitAudioPlan{}, fmt.Errorf("video input %s has invalid stream metadata", info.FilePath)
		}
		videos = append(videos, FitVideoInput{
			FilePath:   info.FilePath,
			Width:      v.Width,
			Height:     v.Height,
			FrameRate:  v.FrameRate,
			FrameCount: v.FrameCount,
			DurationS:  v.DurationS,
		})
	}

	targetFps := firstVideo.FrameRate
	targetTotalFrames := int(math.Round(targetDurationS * targetFps))
	if targetTotalFrames < 1 {
		targetTotalFrames = 1
	}

	segments := computeFitSegments(videos, targetTotalFrames, targetFps, req.FitMode)
	warnings := collectSpeedWarnings(segments, req.FitMode)

	audioSampleRate := audioStream.SampleRate
	if audioSampleRate <= 0 {
		audioSampleRate = 48000
	}
	outputDurationS := float64(targetTotalFrames) / targetFps
	outputPath := media.ResolveOutputFilePath(req.OutputFilePath, videos[0].FilePath, "_fit")

	return FitAudioPlan{
		Videos:          videos,
		AudioFilePath:   req.AudioFilePath,
		OutputFilePath:  outputPath,
		FitMode:         req.FitMode,
		AudioStartS:     audioStartS,
		AudioFadeOutS:   req.AudioFadeOutS,
		AudioSampleRate: audioSampleRate,
		TargetWidth:     firstVideo.Width,
		TargetHeight:    firstVideo.Height,
		TargetFrameRate: targetFps,
		TargetDurationS: targetDurationS,
		OutputFrames:    targetTotalFrames,
		OutputDurationS: outputDurationS,
		Segments:        segments,
		Warnings:        warnings,
		Color:           firstVideo.Color,
	}, nil
}

func computeFitSegments(videos []FitVideoInput, targetFrames int, targetFps float64, mode models.FitMode) []models.FitSegmentPlan {
	clipFrames := make([]int, len(videos))
	for i, v := range videos {
		f := int(math.Round(v.DurationS * targetFps))
		if f < 1 {
			f = 1
		}
		clipFrames[i] = f
	}

	var chosenIndices []int
	accumFrames := 0
	for {
		idx := len(chosenIndices) % len(videos)
		nextFrames := clipFrames[idx]
		if accumFrames+nextFrames > targetFrames {
			break
		}
		chosenIndices = append(chosenIndices, idx)
		accumFrames += nextFrames
	}

	remainingFrames := targetFrames - accumFrames
	switch mode {
	case models.FitModeSpeedupLast:
		if len(chosenIndices) == 0 || remainingFrames > 0 {
			nextIdx := len(chosenIndices) % len(videos)
			chosenIndices = append(chosenIndices, nextIdx)
		}
		return buildTailAdjustedSegments(videos, clipFrames, chosenIndices, targetFrames, targetFps)

	case models.FitModeNearestLast:
		if len(chosenIndices) == 0 {
			chosenIndices = append(chosenIndices, 0)
			return buildTailAdjustedSegments(videos, clipFrames, chosenIndices, targetFrames, targetFps)
		}
		if remainingFrames == 0 {
			return buildTailAdjustedSegments(videos, clipFrames, chosenIndices, targetFrames, targetFps)
		}
		prevIdx := chosenIndices[len(chosenIndices)-1]
		prevFrames := clipFrames[prevIdx]
		slowFactor := float64(prevFrames) / float64(prevFrames+remainingFrames)
		slowDist := speedDistortion(slowFactor)

		nextIdx := len(chosenIndices) % len(videos)
		nextFrames := clipFrames[nextIdx]
		fastFactor := float64(nextFrames) / float64(remainingFrames)
		fastDist := speedDistortion(fastFactor)

		if fastDist <= slowDist {
			chosenIndices = append(chosenIndices, nextIdx)
		}
		return buildTailAdjustedSegments(videos, clipFrames, chosenIndices, targetFrames, targetFps)

	case models.FitModeUniform:
		if len(chosenIndices) == 0 {
			chosenIndices = append(chosenIndices, 0)
		} else if remainingFrames > 0 {
			nextIdx := len(chosenIndices) % len(videos)
			nextTotal := accumFrames + clipFrames[nextIdx]
			slowDist := speedDistortion(float64(accumFrames) / float64(targetFrames))
			fastDist := speedDistortion(float64(nextTotal) / float64(targetFrames))
			if fastDist < slowDist {
				chosenIndices = append(chosenIndices, nextIdx)
			}
		}
		return buildUniformSegments(videos, clipFrames, chosenIndices, targetFrames, targetFps)

	default:
		if len(chosenIndices) == 0 || remainingFrames > 0 {
			chosenIndices = append(chosenIndices, len(chosenIndices)%len(videos))
		}
		return buildTailAdjustedSegments(videos, clipFrames, chosenIndices, targetFrames, targetFps)
	}
}

func buildTailAdjustedSegments(videos []FitVideoInput, clipFrames []int, indices []int, targetFrames int, targetFps float64) []models.FitSegmentPlan {
	segments := make([]models.FitSegmentPlan, len(indices))
	usedFrames := 0
	for i, vidIdx := range indices {
		v := videos[vidIdx]
		srcFrames := clipFrames[vidIdx]
		outFrames := srcFrames
		if i == len(indices)-1 {
			outFrames = targetFrames - usedFrames
			if outFrames < 1 {
				outFrames = 1
			}
		}
		usedFrames += outFrames
		targetS := float64(outFrames) / targetFps
		speed := v.DurationS / targetS
		if outFrames == srcFrames && math.Abs(speed-1.0) < 1e-4 {
			speed = 1.0
		}
		segments[i] = models.FitSegmentPlan{
			VideoIndex:       vidIdx,
			VideoFilePath:    v.FilePath,
			SourceDurationS:  v.DurationS,
			TargetDurationS:  targetS,
			SpeedFactor:      speed,
			OutputFrameCount: outFrames,
		}
	}
	return segments
}

func buildUniformSegments(videos []FitVideoInput, clipFrames []int, indices []int, targetFrames int, targetFps float64) []models.FitSegmentPlan {
	totalRawFrames := 0
	for _, vidIdx := range indices {
		totalRawFrames += clipFrames[vidIdx]
	}
	segments := make([]models.FitSegmentPlan, len(indices))
	usedFrames := 0
	for i, vidIdx := range indices {
		v := videos[vidIdx]
		outFrames := int(math.Round(float64(clipFrames[vidIdx]) * float64(targetFrames) / float64(totalRawFrames)))
		if i == len(indices)-1 {
			outFrames = targetFrames - usedFrames
		}
		if outFrames < 1 {
			outFrames = 1
		}
		usedFrames += outFrames
		targetS := float64(outFrames) / targetFps
		speed := v.DurationS / targetS
		if math.Abs(speed-1.0) < 1e-4 {
			speed = 1.0
		}
		segments[i] = models.FitSegmentPlan{
			VideoIndex:       vidIdx,
			VideoFilePath:    v.FilePath,
			SourceDurationS:  v.DurationS,
			TargetDurationS:  targetS,
			SpeedFactor:      speed,
			OutputFrameCount: outFrames,
		}
	}
	return segments
}

func speedDistortion(speed float64) float64 {
	if speed <= 0 {
		return math.Inf(1)
	}
	if speed >= 1.0 {
		return speed
	}
	return 1.0 / speed
}

func collectSpeedWarnings(segments []models.FitSegmentPlan, mode models.FitMode) []string {
	var warnings []string
	for i, seg := range segments {
		if seg.SpeedFactor > highSpeedWarningThreshold {
			warnings = append(warnings, fmt.Sprintf(
				"segment %d runs at %.2fx speed to fit audio duration; consider --fit-mode %s or --fit-mode %s for gentler speed adjustment",
				i+1, seg.SpeedFactor, models.FitModeNearestLast, models.FitModeUniform,
			))
		} else if seg.SpeedFactor < lowSpeedWarningThreshold {
			warnings = append(warnings, fmt.Sprintf(
				"segment %d runs at %.2fx speed (slowdown > 2x) under --fit-mode %s",
				i+1, seg.SpeedFactor, mode,
			))
		}
	}
	return warnings
}

func BuildFitAudioFfmpegArgs(plan FitAudioPlan, encode models.EncodeOptions) []string {
	fpsStr := media.FormatFrameRate(plan.TargetFrameRate)
	var args []string
	for _, v := range plan.Videos {
		args = append(args, "-i", v.FilePath)
	}
	audioInputIdx := len(plan.Videos)
	args = append(args, "-i", plan.AudioFilePath)

	var filters []string
	usageCounts := make([]int, len(plan.Videos))
	for _, seg := range plan.Segments {
		usageCounts[seg.VideoIndex]++
	}
	for videoIdx, count := range usageCounts {
		if count <= 1 {
			continue
		}
		var splitOuts []string
		for k := 0; k < count; k++ {
			splitOuts = append(splitOuts, fmt.Sprintf("[vin_%d_%d]", videoIdx, k))
		}
		filters = append(filters, fmt.Sprintf("[%d:v]split=%d%s", videoIdx, count, strings.Join(splitOuts, "")))
	}

	nextSplitIdx := make([]int, len(plan.Videos))
	var segLabels []string
	for i, seg := range plan.Segments {
		v := plan.Videos[seg.VideoIndex]
		inputLabel := fmt.Sprintf("[%d:v]", seg.VideoIndex)
		if usageCounts[seg.VideoIndex] > 1 {
			inputLabel = fmt.Sprintf("[vin_%d_%d]", seg.VideoIndex, nextSplitIdx[seg.VideoIndex])
			nextSplitIdx[seg.VideoIndex]++
		}
		label := fmt.Sprintf("seg_%d", i)
		var chain []string
		chain = append(chain, fmt.Sprintf("trim=start_frame=0:end_frame=%d", v.FrameCount))
		if math.Abs(seg.SpeedFactor-1.0) < 1e-4 {
			chain = append(chain, "setpts=PTS-STARTPTS")
		} else {
			chain = append(chain, fmt.Sprintf("setpts=(PTS-STARTPTS)/%.8f", seg.SpeedFactor))
		}
		if v.Width != plan.TargetWidth || v.Height != plan.TargetHeight {
			chain = append(chain, fmt.Sprintf(
				"scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1",
				plan.TargetWidth, plan.TargetHeight, plan.TargetWidth, plan.TargetHeight,
			))
		}
		chain = append(chain,
			fmt.Sprintf("fps=%s", fpsStr),
			"tpad=stop_mode=clone:stop=2",
			fmt.Sprintf("trim=start_frame=0:end_frame=%d", seg.OutputFrameCount),
			"setpts=PTS-STARTPTS",
			"format=yuv420p",
		)
		filters = append(filters, fmt.Sprintf("%s%s[%s]", inputLabel, strings.Join(chain, ","), label))
		segLabels = append(segLabels, "["+label+"]")
	}

	if len(segLabels) == 1 {
		filters = append(filters, fmt.Sprintf("%snull[vout]", segLabels[0]))
	} else {
		filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[vout]", strings.Join(segLabels, ""), len(segLabels)))
	}

	audioSamples := int(math.Round(plan.OutputDurationS * float64(plan.AudioSampleRate)))
	startSamples := int(math.Round(plan.AudioStartS * float64(plan.AudioSampleRate)))
	audioChain := fmt.Sprintf(
		"[%d:a]aresample=%d,atrim=start_sample=%d:end_sample=%d,asetpts=PTS-STARTPTS",
		audioInputIdx, plan.AudioSampleRate, startSamples, startSamples+audioSamples,
	)
	if plan.AudioFadeOutS > 0 {
		fadeS := math.Min(plan.AudioFadeOutS, plan.OutputDurationS)
		fadeStart := math.Max(0, plan.OutputDurationS-fadeS)
		audioChain += fmt.Sprintf(",afade=t=out:st=%.6f:d=%.6f", fadeStart, fadeS)
	}
	audioChain += "[aout]"
	filters = append(filters, audioChain)

	args = append(args,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", "[vout]",
		"-map", "[aout]",
		"-c:v", "libx264",
		"-crf", strconv.Itoa(encode.Crf),
		"-preset", encode.Preset,
		"-r", fpsStr,
	)
	args = append(args, media.ColorMetadataArgs(plan.Color)...)
	args = append(args,
		"-c:a", "aac",
		"-b:a", encode.AudioBitrate,
		"-ar", strconv.Itoa(plan.AudioSampleRate),
		"-movflags", "+faststart",
		plan.OutputFilePath,
	)
	return args
}
