package cli

import (
	"os"

	"github.com/Deimvis/go-ext/go1.25/xoptional"
	"github.com/spf13/cobra"

	"github.com/Deimvis/showcase-video-tooling/src/models"
	"github.com/Deimvis/showcase-video-tooling/src/pipeline"
)

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "svt",
		Short:         "Showcase video tooling for seamless looping and audio-track fitting",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		newProbeCommand(),
		newLoopCommand(),
		newRepeatCommand(),
		newFitAudioCommand(),
		newMacosWallpaperCommand(),
	)
	return root
}

func addEncodeFlags(cmd *cobra.Command, encode *models.EncodeOptions) {
	defaults := models.DefaultEncodeOptions()
	cmd.Flags().IntVar(&encode.Crf, "crf", defaults.Crf, "libx264 CRF quality (0-51, lower is higher quality)")
	cmd.Flags().StringVar(&encode.Preset, "preset", defaults.Preset, "libx264 encoding preset")
	cmd.Flags().StringVar(&encode.AudioBitrate, "audio-bitrate", defaults.AudioBitrate, "AAC audio bitrate")
}

func newProbeCommand() *cobra.Command {
	var isJson bool
	cmd := &cobra.Command{
		Use:   "probe <media-file>",
		Short: "Inspect media streams, duration, frame rate, and color metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runApp(cmd.Context(), func(svc *pipeline.Service) error {
				info, err := svc.Probe(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				if isJson {
					return printJson(info)
				}
				renderProbe(os.Stdout, info)
				return nil
			})
		},
	}
	cmd.Flags().BoolVar(&isJson, "json", false, "output result as JSON")
	return cmd
}

func newLoopCommand() *cobra.Command {
	var outputPath string
	var method string
	var crossfadeS float64
	var splitS float64
	var repeatCount int
	var isMuted bool
	var isJson bool
	encode := models.DefaultEncodeOptions()

	cmd := &cobra.Command{
		Use:   "loop <video-file>",
		Short: "Transform a video into a seamless loop (crossfade or pingpong), optionally repeated N times",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := models.LoopRequest{
				InputFilePath: args[0],
				Method:        models.LoopMethod(method),
				CrossfadeS:    crossfadeS,
				RepeatCount:   repeatCount,
				IsMuted:       isMuted,
				Encode:        encode,
			}
			if outputPath != "" {
				req.OutputFilePath.SetValue(outputPath)
			}
			if cmd.Flags().Changed("split-s") {
				req.SplitS.SetValue(splitS)
			}
			return runApp(cmd.Context(), func(svc *pipeline.Service) error {
				res, err := svc.Loop(cmd.Context(), req)
				if err != nil {
					return err
				}
				if isJson {
					return printJson(res)
				}
				renderLoopResult(os.Stdout, res)
				return nil
			})
		},
	}
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "output video file path (defaults to <input>_loop<ext>)")
	cmd.Flags().StringVar(&method, "method", string(models.LoopMethodCrossfade), "loop method: crossfade or pingpong")
	cmd.Flags().Float64Var(&crossfadeS, "crossfade-s", 0.5, "crossfade duration in seconds for crossfade method")
	cmd.Flags().Float64Var(&splitS, "split-s", 0, "split point in seconds for crossfade method (defaults to half duration)")
	cmd.Flags().IntVarP(&repeatCount, "repeat", "n", 1, "number of seamless loop cycles to concatenate")
	cmd.Flags().BoolVar(&isMuted, "mute", false, "strip audio track from output")
	cmd.Flags().BoolVar(&isJson, "json", false, "output result as JSON")
	addEncodeFlags(cmd, &encode)
	return cmd
}

func newRepeatCommand() *cobra.Command {
	var outputPath string
	var repeatCount int
	var isMuted bool
	var isJson bool
	encode := models.DefaultEncodeOptions()

	cmd := &cobra.Command{
		Use:   "repeat <video-file>...",
		Short: "Concatenate one or more looped videos N times without audio seam clicks",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := models.RepeatRequest{
				InputFilePaths: args,
				RepeatCount:    repeatCount,
				IsMuted:        isMuted,
				Encode:         encode,
			}
			if outputPath != "" {
				req.OutputFilePath = xoptional.New(outputPath)
			}
			return runApp(cmd.Context(), func(svc *pipeline.Service) error {
				res, err := svc.Repeat(cmd.Context(), req)
				if err != nil {
					return err
				}
				if isJson {
					return printJson(res)
				}
				renderRepeatResult(os.Stdout, res)
				return nil
			})
		},
	}
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "output video file path")
	cmd.Flags().IntVarP(&repeatCount, "count", "n", 2, "number of times to repeat the input video sequence")
	cmd.Flags().BoolVar(&isMuted, "mute", false, "strip audio track from output")
	cmd.Flags().BoolVar(&isJson, "json", false, "output result as JSON")
	addEncodeFlags(cmd, &encode)
	return cmd
}

func newFitAudioCommand() *cobra.Command {
	var audioFilePath string
	var outputPath string
	var fitMode string
	var audioStartS float64
	var targetDurationS float64
	var audioFadeOutS float64
	var isJson bool
	encode := models.DefaultEncodeOptions()

	cmd := &cobra.Command{
		Use:   "fit-audio <video-file>...",
		Short: "Link looped videos to match an audio track duration (speeding up the last element) and mux the audio",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := models.FitAudioRequest{
				VideoFilePaths: args,
				AudioFilePath:  audioFilePath,
				FitMode:        models.FitMode(fitMode),
				AudioFadeOutS:  audioFadeOutS,
				Encode:         encode,
			}
			if outputPath != "" {
				req.OutputFilePath.SetValue(outputPath)
			}
			if cmd.Flags().Changed("audio-start-s") {
				req.AudioStartS.SetValue(audioStartS)
			}
			if cmd.Flags().Changed("duration-s") {
				req.TargetDurationS.SetValue(targetDurationS)
			}
			return runApp(cmd.Context(), func(svc *pipeline.Service) error {
				res, err := svc.FitAudio(cmd.Context(), req)
				if err != nil {
					return err
				}
				if isJson {
					return printJson(res)
				}
				renderFitAudioResult(os.Stdout, res)
				return nil
			})
		},
	}
	cmd.Flags().StringVarP(&audioFilePath, "audio", "a", "", "audio track file path (required)")
	_ = cmd.MarkFlagRequired("audio")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "output video file path (defaults to <first-video>_fit<ext>)")
	cmd.Flags().StringVar(&fitMode, "fit-mode", string(models.FitModeSpeedupLast), "duration fit mode: speedup-last, nearest-last, or uniform")
	cmd.Flags().Float64Var(&audioStartS, "audio-start-s", 0, "start offset in the audio track in seconds")
	cmd.Flags().Float64Var(&targetDurationS, "duration-s", 0, "override target duration in seconds (defaults to remaining audio duration)")
	cmd.Flags().Float64Var(&audioFadeOutS, "audio-fade-out-s", 0, "optional audio fade-out duration at the end in seconds")
	cmd.Flags().BoolVar(&isJson, "json", false, "output result as JSON")
	addEncodeFlags(cmd, &encode)
	return cmd
}

func newMacosWallpaperCommand() *cobra.Command {
	var outputPath string
	var installScriptPath string
	var isSkippingInstallScript bool
	var width int
	var height int
	var isJson bool
	encode := models.EncodeOptions{
		Crf:          18,
		Preset:       "medium",
		AudioBitrate: "192k",
	}

	cmd := &cobra.Command{
		Use:   "macos-wallpaper <video-file>",
		Short: "Export a muted HEVC (hvc1) .mov for macOS live-wallpaper apps and Lock Screen Aerial swap, plus an install script",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := models.MacosWallpaperRequest{
				InputFilePath:          args[0],
				IsWritingInstallScript: !isSkippingInstallScript,
				Encode:                 encode,
			}
			if outputPath != "" {
				req.OutputFilePath.SetValue(outputPath)
			}
			if installScriptPath != "" {
				req.InstallScriptFilePath.SetValue(installScriptPath)
			}
			if cmd.Flags().Changed("width") {
				req.TargetWidth.SetValue(width)
			}
			if cmd.Flags().Changed("height") {
				req.TargetHeight.SetValue(height)
			}
			return runApp(cmd.Context(), func(svc *pipeline.Service) error {
				res, err := svc.MacosWallpaper(cmd.Context(), req)
				if err != nil {
					return err
				}
				if isJson {
					return printJson(res)
				}
				renderMacosWallpaperResult(os.Stdout, res)
				return nil
			})
		},
	}
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "output .mov file path (defaults to <input>_wallpaper.mov)")
	cmd.Flags().StringVar(&installScriptPath, "install-script", "", "install script path (defaults to <output-stem>_install.sh)")
	cmd.Flags().BoolVar(&isSkippingInstallScript, "no-install-script", false, "skip generating the macOS Aerial swap install script")
	cmd.Flags().IntVar(&width, "width", 0, "optional target width in pixels (must be set with --height)")
	cmd.Flags().IntVar(&height, "height", 0, "optional target height in pixels (must be set with --width)")
	cmd.Flags().IntVar(&encode.Crf, "crf", encode.Crf, "libx265 CRF quality (0-51, lower is higher quality)")
	cmd.Flags().StringVar(&encode.Preset, "preset", encode.Preset, "libx265 encoding preset")
	cmd.Flags().BoolVar(&isJson, "json", false, "output result as JSON")
	return cmd
}
