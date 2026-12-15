package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Deimvis/showcase-video-tooling/src/models"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			PaddingBottom(1)
	keyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			Width(18)
	valueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255"))
	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214"))
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 2)
)

func renderKeyValue(key string, value string) string {
	return keyStyle.Render(key) + valueStyle.Render(value)
}

func renderProbe(w io.Writer, info models.MediaInfo) {
	lines := []string{
		titleStyle.Render("Media Probe"),
		renderKeyValue("file", info.FilePath),
		renderKeyValue("duration", fmt.Sprintf("%.3fs", info.DurationS)),
		renderKeyValue("size", fmt.Sprintf("%.2f MB", float64(info.SizeBytes)/(1024*1024))),
	}
	if info.Video.HasValue() {
		v := info.Video.Value()
		lines = append(lines, renderKeyValue(
			"video",
			fmt.Sprintf("%s %dx%d @ %.3f fps (%d frames, %.3fs)", v.CodecName, v.Width, v.Height, v.FrameRate, v.FrameCount, v.DurationS),
		))
	}
	if info.Audio.HasValue() {
		a := info.Audio.Value()
		lines = append(lines, renderKeyValue(
			"audio",
			fmt.Sprintf("%s %d Hz %dch (%.3fs)", a.CodecName, a.SampleRate, a.ChannelCount, a.DurationS),
		))
	}
	fmt.Fprintln(w, boxStyle.Render(strings.Join(lines, "\n")))
}

func renderLoopResult(w io.Writer, res models.LoopResult) {
	lines := []string{
		titleStyle.Render("Seamless Loop Created"),
		renderKeyValue("output", res.OutputFilePath),
		renderKeyValue("method", string(res.Method)),
		renderKeyValue("cycle", fmt.Sprintf("%.3fs", res.CycleDurationS)),
		renderKeyValue("repeat", fmt.Sprintf("%dx", res.RepeatCount)),
		renderKeyValue("duration", fmt.Sprintf("%.3fs (%d frames @ %.3f fps)", res.OutputDurationS, res.FrameCount, res.FrameRate)),
		renderKeyValue("audio", fmt.Sprintf("%t", res.IsAudioPresent)),
	}
	fmt.Fprintln(w, boxStyle.Render(strings.Join(lines, "\n")))
}

func renderRepeatResult(w io.Writer, res models.RepeatResult) {
	lines := []string{
		titleStyle.Render("Repeated Video Created"),
		renderKeyValue("output", res.OutputFilePath),
		renderKeyValue("inputs", fmt.Sprintf("%d file(s)", len(res.InputFilePaths))),
		renderKeyValue("repeat", fmt.Sprintf("%dx", res.RepeatCount)),
		renderKeyValue("duration", fmt.Sprintf("%.3fs (%d frames @ %.3f fps)", res.OutputDurationS, res.FrameCount, res.FrameRate)),
		renderKeyValue("audio", fmt.Sprintf("%t", res.IsAudioPresent)),
	}
	fmt.Fprintln(w, boxStyle.Render(strings.Join(lines, "\n")))
}

func renderFitAudioResult(w io.Writer, res models.FitAudioResult) {
	lines := []string{
		titleStyle.Render("Audio-Fitted Showcase Created"),
		renderKeyValue("output", res.OutputFilePath),
		renderKeyValue("audio", res.AudioFilePath),
		renderKeyValue("fit mode", string(res.FitMode)),
		renderKeyValue("duration", fmt.Sprintf("%.3fs (%d frames @ %.3f fps)", res.OutputDurationS, res.FrameCount, res.FrameRate)),
		renderKeyValue("segments", fmt.Sprintf("%d", len(res.Segments))),
	}
	for i, seg := range res.Segments {
		lines = append(lines, renderKeyValue(
			fmt.Sprintf("  #%d", i+1),
			fmt.Sprintf("%.3fs -> %.3fs (%.3fx, %d frames)", seg.SourceDurationS, seg.TargetDurationS, seg.SpeedFactor, seg.OutputFrameCount),
		))
	}
	for _, warn := range res.Warnings {
		lines = append(lines, warnStyle.Render("warning: "+warn))
	}
	fmt.Fprintln(w, boxStyle.Render(strings.Join(lines, "\n")))
}

func renderMacosWallpaperResult(w io.Writer, res models.MacosWallpaperResult) {
	lines := []string{
		titleStyle.Render("macOS Live Wallpaper Created"),
		renderKeyValue("output", res.OutputFilePath),
		renderKeyValue("video", fmt.Sprintf("%s (hvc1) %dx%d @ %.3f fps (%d frames, %.3fs)", res.CodecName, res.Width, res.Height, res.FrameRate, res.FrameCount, res.DurationS)),
		renderKeyValue("audio", "muted"),
	}
	if res.InstallScriptFilePath != "" {
		lines = append(lines, renderKeyValue("install script", res.InstallScriptFilePath))
	}
	fmt.Fprintln(w, boxStyle.Render(strings.Join(lines, "\n")))
}

func renderStaticWallpaperResult(w io.Writer, res models.StaticWallpaperResult) {
	lines := []string{
		titleStyle.Render("Static Wallpapers Created"),
		renderKeyValue("source", res.InputFilePath),
		renderKeyValue("frame time", fmt.Sprintf("%.3fs", res.FrameTimeS)),
	}
	for _, item := range res.Items {
		lines = append(lines, renderKeyValue(
			string(item.Target),
			fmt.Sprintf("%s (%dx%d)", item.FilePath, item.Width, item.Height),
		))
	}
	fmt.Fprintln(w, boxStyle.Render(strings.Join(lines, "\n")))
}

func renderMacosAppResult(w io.Writer, res models.MacosAppResult) {
	lines := []string{
		titleStyle.Render("macOS Live Wallpaper App Created"),
		renderKeyValue("app bundle", res.AppPath),
		renderKeyValue("name", res.AppName),
		renderKeyValue("bundle id", res.BundleId),
		renderKeyValue("archs", strings.Join(res.Architectures, ", ")),
		renderKeyValue("video", fmt.Sprintf("%dx%d (%.3fs, muted HEVC)", res.Width, res.Height, res.DurationS)),
	}
	if res.ZipFilePath != "" {
		lines = append(lines, renderKeyValue("zip archive", res.ZipFilePath))
	}
	fmt.Fprintln(w, boxStyle.Render(strings.Join(lines, "\n")))
}
