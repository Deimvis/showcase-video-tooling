package models

type LoopResult struct {
	InputFilePath   string     `json:"input_file_path"`
	OutputFilePath  string     `json:"output_file_path"`
	Method          LoopMethod `json:"method"`
	CycleDurationS  float64    `json:"cycle_duration_s"`
	OutputDurationS float64    `json:"output_duration_s"`
	RepeatCount     int        `json:"repeat_count"`
	FrameCount      int        `json:"frame_count"`
	FrameRate       float64    `json:"frame_rate"`
	IsAudioPresent  bool       `json:"is_audio_present"`
}

type RepeatResult struct {
	InputFilePaths  []string `json:"input_file_paths"`
	OutputFilePath  string   `json:"output_file_path"`
	RepeatCount     int      `json:"repeat_count"`
	OutputDurationS float64  `json:"output_duration_s"`
	FrameCount      int      `json:"frame_count"`
	FrameRate       float64  `json:"frame_rate"`
	IsAudioPresent  bool     `json:"is_audio_present"`
}

type FitSegmentPlan struct {
	VideoIndex       int     `json:"video_index"`
	VideoFilePath    string  `json:"video_file_path"`
	SourceDurationS  float64 `json:"source_duration_s"`
	TargetDurationS  float64 `json:"target_duration_s"`
	SpeedFactor      float64 `json:"speed_factor"`
	OutputFrameCount int     `json:"output_frame_count"`
}

type FitAudioResult struct {
	VideoFilePaths  []string         `json:"video_file_paths"`
	AudioFilePath   string           `json:"audio_file_path"`
	OutputFilePath  string           `json:"output_file_path"`
	FitMode         FitMode          `json:"fit_mode"`
	TargetDurationS float64          `json:"target_duration_s"`
	OutputDurationS float64          `json:"output_duration_s"`
	FrameCount      int              `json:"frame_count"`
	FrameRate       float64          `json:"frame_rate"`
	Segments        []FitSegmentPlan `json:"segments"`
	Warnings        []string         `json:"warnings,omitempty"`
}

type MacosWallpaperResult struct {
	InputFilePath         string  `json:"input_file_path"`
	OutputFilePath        string  `json:"output_file_path"`
	InstallScriptFilePath string  `json:"install_script_file_path,omitempty"`
	Width                 int     `json:"width"`
	Height                int     `json:"height"`
	DurationS             float64 `json:"duration_s"`
	FrameCount            int     `json:"frame_count"`
	FrameRate             float64 `json:"frame_rate"`
	CodecName             string  `json:"codec_name"`
}
