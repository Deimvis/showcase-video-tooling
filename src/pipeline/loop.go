package pipeline

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Deimvis/showcase-video-tooling/src/media"
	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type LoopPlan struct {
	Method          models.LoopMethod
	InputFilePath   string
	OutputFilePath  string
	TotalFrames     int
	SplitFrame      int
	CrossfadeFrames int
	CycleFrames     int
	OutputFrames    int
	RepeatCount     int
	FrameRate       float64
	CycleDurationS  float64
	OutputDurationS float64
	IsAudioPresent  bool
	AudioSampleRate int
	Color           models.ColorProfile
}

func PlanLoop(req models.LoopRequest, info models.MediaInfo) (LoopPlan, error) {
	if !info.Video.HasValue() {
		return LoopPlan{}, fmt.Errorf("input %s has no video stream", req.InputFilePath)
	}
	video := info.Video.Value()
	if video.FrameRate <= 0 {
		return LoopPlan{}, fmt.Errorf("input %s has invalid frame rate %g", req.InputFilePath, video.FrameRate)
	}
	if video.FrameCount <= 0 {
		return LoopPlan{}, fmt.Errorf("input %s has invalid frame count %d", req.InputFilePath, video.FrameCount)
	}

	isAudioPresent := info.Audio.HasValue() && !req.IsMuted
	audioSampleRate := 48000
	if isAudioPresent {
		sr := info.Audio.Value().SampleRate
		if sr > 0 {
			audioSampleRate = sr
		}
	}

	suffix := "_loop"
	if req.RepeatCount > 1 {
		suffix = fmt.Sprintf("_loop%d", req.RepeatCount)
	}
	outputPath := media.ResolveOutputFilePath(req.OutputFilePath, req.InputFilePath, suffix)

	plan := LoopPlan{
		Method:          req.Method,
		InputFilePath:   req.InputFilePath,
		OutputFilePath:  outputPath,
		TotalFrames:     video.FrameCount,
		RepeatCount:     req.RepeatCount,
		FrameRate:       video.FrameRate,
		IsAudioPresent:  isAudioPresent,
		AudioSampleRate: audioSampleRate,
		Color:           video.Color,
	}

	switch req.Method {
	case models.LoopMethodCrossfade:
		if video.FrameCount < 4 {
			return LoopPlan{}, fmt.Errorf("video needs at least 4 frames for crossfade loop, got %d", video.FrameCount)
		}
		crossfadeFrames := int(math.Round(req.CrossfadeS * video.FrameRate))
		if crossfadeFrames < 1 {
			return LoopPlan{}, fmt.Errorf("crossfade_s %g is shorter than 1 frame at %.2f fps", req.CrossfadeS, video.FrameRate)
		}
		splitFrame := video.FrameCount / 2
		if req.SplitS.HasValue() {
			splitFrame = int(math.Round(req.SplitS.Value() * video.FrameRate))
		}
		if splitFrame <= crossfadeFrames {
			return LoopPlan{}, fmt.Errorf("split frame %d must be greater than crossfade frames %d", splitFrame, crossfadeFrames)
		}
		if video.FrameCount-splitFrame <= crossfadeFrames {
			return LoopPlan{}, fmt.Errorf("second half (%d frames) must be greater than crossfade frames %d", video.FrameCount-splitFrame, crossfadeFrames)
		}
		plan.SplitFrame = splitFrame
		plan.CrossfadeFrames = crossfadeFrames
		plan.CycleFrames = video.FrameCount - crossfadeFrames
	case models.LoopMethodPingPong:
		if video.FrameCount < 3 {
			return LoopPlan{}, fmt.Errorf("video needs at least 3 frames for pingpong loop, got %d", video.FrameCount)
		}
		plan.CycleFrames = 2*video.FrameCount - 2
	default:
		return LoopPlan{}, fmt.Errorf("unsupported loop method %q", req.Method)
	}

	plan.OutputFrames = plan.CycleFrames * req.RepeatCount
	plan.CycleDurationS = float64(plan.CycleFrames) / video.FrameRate
	plan.OutputDurationS = float64(plan.OutputFrames) / video.FrameRate
	return plan, nil
}

func BuildLoopFfmpegArgs(plan LoopPlan, encode models.EncodeOptions) []string {
	fpsStr := media.FormatFrameRate(plan.FrameRate)
	var filters []string

	switch plan.Method {
	case models.LoopMethodCrossfade:
		crossfadeS := float64(plan.CrossfadeFrames) / plan.FrameRate
		firstHalfS := float64(plan.TotalFrames-plan.SplitFrame) / plan.FrameRate
		offsetS := firstHalfS - crossfadeS

		vChain := fmt.Sprintf(
			"[0:v]split=2[va][vb];"+
				"[vb]trim=start_frame=%d:end_frame=%d,setpts=PTS-STARTPTS[v_first];"+
				"[va]trim=start_frame=0:end_frame=%d,setpts=PTS-STARTPTS[v_second];"+
				"[v_first][v_second]xfade=transition=fade:duration=%.6f:offset=%.6f,format=yuv420p",
			plan.SplitFrame, plan.TotalFrames,
			plan.SplitFrame,
			crossfadeS, offsetS,
		)
		if plan.RepeatCount > 1 {
			vChain += fmt.Sprintf(",loop=loop=%d:size=%d:start=0,setpts=N/%s/TB", plan.RepeatCount-1, plan.CycleFrames, fpsStr)
		}
		vChain += "[vout]"
		filters = append(filters, vChain)

		if plan.IsAudioPresent {
			splitSamples := int(math.Round(float64(plan.SplitFrame) / plan.FrameRate * float64(plan.AudioSampleRate)))
			totalSamples := int(math.Round(float64(plan.TotalFrames) / plan.FrameRate * float64(plan.AudioSampleRate)))
			fadeSamples := int(math.Round(crossfadeS * float64(plan.AudioSampleRate)))
			cycleSamples := totalSamples - fadeSamples
			aChain := fmt.Sprintf(
				"[0:a]asplit=2[aa][ab];"+
					"[ab]atrim=start_sample=%d:end_sample=%d,asetpts=PTS-STARTPTS[a_first];"+
					"[aa]atrim=start_sample=0:end_sample=%d,asetpts=PTS-STARTPTS[a_second];"+
					"[a_first][a_second]acrossfade=ns=%d:c1=tri:c2=tri",
				splitSamples, totalSamples,
				splitSamples,
				fadeSamples,
			)
			if plan.RepeatCount > 1 {
				aChain += fmt.Sprintf(",aloop=loop=%d:size=%d:start=0,asetpts=N/SR/TB", plan.RepeatCount-1, cycleSamples)
			}
			aChain += "[aout]"
			filters = append(filters, aChain)
		}

	case models.LoopMethodPingPong:
		vChain := fmt.Sprintf(
			"[0:v]split=2[vf][vr];"+
				"[vf]trim=start_frame=0:end_frame=%d,setpts=PTS-STARTPTS[v_fwd];"+
				"[vr]trim=start_frame=1:end_frame=%d,setpts=PTS-STARTPTS,reverse[v_rev];"+
				"[v_fwd][v_rev]concat=n=2:v=1:a=0,format=yuv420p",
			plan.TotalFrames,
			plan.TotalFrames-1,
		)
		if plan.RepeatCount > 1 {
			vChain += fmt.Sprintf(",loop=loop=%d:size=%d:start=0,setpts=N/%s/TB", plan.RepeatCount-1, plan.CycleFrames, fpsStr)
		}
		vChain += "[vout]"
		filters = append(filters, vChain)

		if plan.IsAudioPresent {
			frameSamples := float64(plan.AudioSampleRate) / plan.FrameRate
			totalSamples := int(math.Round(float64(plan.TotalFrames) * frameSamples))
			revStart := int(math.Round(frameSamples))
			revEnd := int(math.Round(float64(plan.TotalFrames-1) * frameSamples))
			cycleSamples := totalSamples + (revEnd - revStart)
			aChain := fmt.Sprintf(
				"[0:a]asplit=2[af][ar];"+
					"[af]atrim=start_sample=0:end_sample=%d,asetpts=PTS-STARTPTS[a_fwd];"+
					"[ar]atrim=start_sample=%d:end_sample=%d,asetpts=PTS-STARTPTS,areverse[a_rev];"+
					"[a_fwd][a_rev]concat=n=2:v=0:a=1",
				totalSamples,
				revStart, revEnd,
			)
			if plan.RepeatCount > 1 {
				aChain += fmt.Sprintf(",aloop=loop=%d:size=%d:start=0,asetpts=N/SR/TB", plan.RepeatCount-1, cycleSamples)
			}
			aChain += "[aout]"
			filters = append(filters, aChain)
		}
	}

	args := []string{
		"-i", plan.InputFilePath,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", "[vout]",
	}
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
