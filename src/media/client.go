package media

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/Deimvis/showcase-video-tooling/src/models"
)

type Runner interface {
	Run(ctx context.Context, binary string, args []string) ([]byte, error)
}

type ExecRunner struct{}

func NewExecRunner() Runner {
	return &ExecRunner{}
}

func (r *ExecRunner) Run(ctx context.Context, binary string, args []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		errText := strings.TrimSpace(stderr.String())
		if errText != "" {
			return nil, fmt.Errorf("%s failed: %w: %s", binary, err, errText)
		}
		return nil, fmt.Errorf("%s failed: %w", binary, err)
	}
	return stdout.Bytes(), nil
}

type Client struct {
	runner        Runner
	ffmpegBinary  string
	ffprobeBinary string
}

func NewClient(runner Runner) *Client {
	return &Client{
		runner:        runner,
		ffmpegBinary:  "ffmpeg",
		ffprobeBinary: "ffprobe",
	}
}

func (c *Client) Probe(ctx context.Context, filePath string) (models.MediaInfo, error) {
	args := []string{
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filePath,
	}
	raw, err := c.runner.Run(ctx, c.ffprobeBinary, args)
	if err != nil {
		return models.MediaInfo{}, fmt.Errorf("probe %s: %w", filePath, err)
	}
	info, err := ParseProbeJson(filePath, raw)
	if err != nil {
		return models.MediaInfo{}, fmt.Errorf("parse probe for %s: %w", filePath, err)
	}
	return info, nil
}

func (c *Client) RunFfmpeg(ctx context.Context, args []string) error {
	fullArgs := append([]string{"-v", "error", "-y"}, args...)
	_, err := c.runner.Run(ctx, c.ffmpegBinary, fullArgs)
	if err != nil {
		return err
	}
	return nil
}

func (c *Client) RunCommand(ctx context.Context, binary string, args []string) ([]byte, error) {
	return c.runner.Run(ctx, binary, args)
}
