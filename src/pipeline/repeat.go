package pipeline

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Deimvis/showcase-video-tooling/src/media"
	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type RepeatInput struct {
	FilePath   string
	FrameCount int
	DurationS  float64
	Width      int
	Height     int
	FrameRate  float64
}

type RepeatPlan struct {
	Inputs          []RepeatInput
	OutputFilePath  string
	RepeatCount     int
	TargetWidth     int
	TargetHeight    int
	TargetFrameRate float64
	OutputFrames    int
	OutputDurationS float64
	IsAudioPresent  bool
	AudioSampleRate int
	Color           models.ColorProfile
}

func PlanRepeat(req models.RepeatRequest, infos []models.MediaInfo) (RepeatPlan, error) {
	if len(infos) == 0 {
		return RepeatPlan{}, fmt.Errorf("at least one input video is required")
	}
	if !infos[0].Video.HasValue() {
		return RepeatPlan{}, fmt.Errorf("input %s has no video stream", infos[0].FilePath)
	}
	firstVideo := infos[0].Video.Value()
	if firstVideo.FrameRate <= 0 || firstVideo.FrameCount <= 0 {
		return RepeatPlan{}, fmt.Errorf("input %s has invalid video stream metadata", infos[0].FilePath)
	}

	isAudioPresent := !req.IsMuted
	audioSampleRate := 48000
	inputs := make([]RepeatInput, 0, len(infos))
	cycleFrames := 0

	for i, info := range infos {
		if !info.Video.HasValue() {
			return RepeatPlan{}, fmt.Errorf("input %s has no video stream", info.FilePath)
		}
		v := info.Video.Value()
		if v.FrameRate <= 0 || v.FrameCount <= 0 {
			return RepeatPlan{}, fmt.Errorf("input %s has invalid video stream metadata", info.FilePath)
		}
		if !info.Audio.HasValue() {
			isAudioPresent = false
		} else if i == 0 && info.Audio.Value().SampleRate > 0 {
			audioSampleRate = info.Audio.Value().SampleRate
		}
		scaledFrames := v.FrameCount
		if math.Abs(v.FrameRate-firstVideo.FrameRate) > 1e-3 {
			scaledFrames = int(math.Round(v.DurationS * firstVideo.FrameRate))
		}
		cycleFrames += scaledFrames
		inputs = append(inputs, RepeatInput{
			FilePath:   info.FilePath,
			FrameCount: scaledFrames,
			DurationS:  float64(scaledFrames) / firstVideo.FrameRate,
			Width:      v.Width,
			Height:     v.Height,
			FrameRate:  v.FrameRate,
		})
	}

	suffix := fmt.Sprintf("_x%d", req.RepeatCount)
	outputPath := media.ResolveOutputFilePath(req.OutputFilePath, infos[0].FilePath, suffix)
	outputFrames := cycleFrames * req.RepeatCount

	return RepeatPlan{
		Inputs:          inputs,
		OutputFilePath:  outputPath,
		RepeatCount:     req.RepeatCount,
		TargetWidth:     firstVideo.Width,
		TargetHeight:    firstVideo.Height,
		TargetFrameRate: firstVideo.FrameRate,
		OutputFrames:    outputFrames,
		OutputDurationS: float64(outputFrames) / firstVideo.FrameRate,
		IsAudioPresent:  isAudioPresent,
		AudioSampleRate: audioSampleRate,
		Color:           firstVideo.Color,
	}, nil
}

func BuildRepeatFfmpegArgs(plan RepeatPlan, encode models.EncodeOptions) []string {
	fpsStr := media.FormatFrameRate(plan.TargetFrameRate)
	var args []string
	for _, inp := range plan.Inputs {
		args = append(args, "-i", inp.FilePath)
	}

	var filters []string
	if len(plan.Inputs) == 1 {
		inp := plan.Inputs[0]
		vChain := fmt.Sprintf("[0:v]trim=start_frame=0:end_frame=%d,setpts=PTS-STARTPTS,format=yuv420p", inp.FrameCount)
		if plan.RepeatCount > 1 {
			vChain += fmt.Sprintf(",loop=loop=%d:size=%d:start=0,setpts=N/%s/TB", plan.RepeatCount-1, inp.FrameCount, fpsStr)
		}
		vChain += "[vout]"
		filters = append(filters, vChain)

		if plan.IsAudioPresent {
			samples := int(math.Round(inp.DurationS * float64(plan.AudioSampleRate)))
			aChain := fmt.Sprintf("[0:a]aresample=%d,atrim=start_sample=0:end_sample=%d,asetpts=PTS-STARTPTS", plan.AudioSampleRate, samples)
			if plan.RepeatCount > 1 {
				aChain += fmt.Sprintf(",aloop=loop=%d:size=%d:start=0,asetpts=N/SR/TB", plan.RepeatCount-1, samples)
			}
			aChain += "[aout]"
			filters = append(filters, aChain)
		}
	} else {
		if plan.RepeatCount > 1 {
			for i := range plan.Inputs {
				var vSplits []string
				var aSplits []string
				for r := 0; r < plan.RepeatCount; r++ {
					vSplits = append(vSplits, fmt.Sprintf("[vin_%d_%d]", i, r))
					aSplits = append(aSplits, fmt.Sprintf("[ain_%d_%d]", i, r))
				}
				filters = append(filters, fmt.Sprintf("[%d:v]split=%d%s", i, plan.RepeatCount, strings.Join(vSplits, "")))
				if plan.IsAudioPresent {
					filters = append(filters, fmt.Sprintf("[%d:a]asplit=%d%s", i, plan.RepeatCount, strings.Join(aSplits, "")))
				}
			}
		}
		var vConcatInputs []string
		var aConcatInputs []string
		for r := 0; r < plan.RepeatCount; r++ {
			for i, inp := range plan.Inputs {
				vInLabel := fmt.Sprintf("[%d:v]", i)
				aInLabel := fmt.Sprintf("[%d:a]", i)
				if plan.RepeatCount > 1 {
					vInLabel = fmt.Sprintf("[vin_%d_%d]", i, r)
					aInLabel = fmt.Sprintf("[ain_%d_%d]", i, r)
				}
				vLabel := fmt.Sprintf("v_%d_%d", r, i)
				vFilter := vInLabel
				if inp.Width != plan.TargetWidth || inp.Height != plan.TargetHeight {
					vFilter += fmt.Sprintf(
						"scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1,",
						plan.TargetWidth, plan.TargetHeight, plan.TargetWidth, plan.TargetHeight,
					)
				}
				vFilter += fmt.Sprintf("fps=%s,trim=start_frame=0:end_frame=%d,setpts=PTS-STARTPTS,format=yuv420p[%s]", fpsStr, inp.FrameCount, vLabel)
				filters = append(filters, vFilter)
				vConcatInputs = append(vConcatInputs, "["+vLabel+"]")

				if plan.IsAudioPresent {
					aLabel := fmt.Sprintf("a_%d_%d", r, i)
					samples := int(math.Round(inp.DurationS * float64(plan.AudioSampleRate)))
					aFilter := fmt.Sprintf("%saresample=%d,aformat=channel_layouts=stereo,atrim=start_sample=0:end_sample=%d,asetpts=PTS-STARTPTS[%s]", aInLabel, plan.AudioSampleRate, samples, aLabel)
					filters = append(filters, aFilter)
					aConcatInputs = append(aConcatInputs, "["+aLabel+"]")
				}
			}
		}
		totalSegs := len(plan.Inputs) * plan.RepeatCount
		filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[vout]", strings.Join(vConcatInputs, ""), totalSegs))
		if plan.IsAudioPresent {
			filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=0:a=1[aout]", strings.Join(aConcatInputs, ""), totalSegs))
		}
	}

	args = append(args, "-filter_complex", strings.Join(filters, ";"), "-map", "[vout]")
	if plan.IsAudioPresent {
		args = append(args, "-map", "[aout]")
	}
	args = append(args,
		"-c:v", "libx264",
		"-crf", strconv.Itoa(encode.Crf),
		"-preset", encode.Preset,
		"-r", fpsStr,
	)
	args = append(args, media.ColorMetadataArgs(plan.Color)...)
	if plan.IsAudioPresent {
		args = append(args,
			"-c:a", "aac",
			"-b:a", encode.AudioBitrate,
			"-ar", strconv.Itoa(plan.AudioSampleRate),
		)
	} else {
		args = append(args, "-an")
	}
	args = append(args, "-movflags", "+faststart", plan.OutputFilePath)
	return args
}
