package media

import (
	"testing"

	"github.com/Deimvis/go-ext/go1.25/xoptional"
	"github.com/stretchr/testify/require"

	"github.com/Deimvis/showcase-video-tooling/src/models"
)

func TestParseProbeJson(t *testing.T) {
	t.Run("video and audio streams", func(t *testing.T) {
		raw := []byte(`{
			"streams": [
				{
					"codec_type": "video",
					"codec_name": "h264",
					"width": 1280,
					"height": 720,
					"avg_frame_rate": "24/1",
					"r_frame_rate": "24/1",
					"nb_frames": "240",
					"duration": "10.000000",
					"color_range": "tv",
					"color_space": "smpte170m",
					"color_transfer": "iec61966-2-1",
					"color_primaries": "bt709"
				},
				{
					"codec_type": "audio",
					"codec_name": "aac",
					"sample_rate": "48000",
					"channels": 2,
					"duration": "10.026667"
				}
			],
			"format": {
				"duration": "10.026667",
				"size": "11272239"
			}
		}`)
		act, err := ParseProbeJson("clip.mp4", raw)
		require.NoError(t, err)
		require.Equal(t, "clip.mp4", act.FilePath)
		require.InDelta(t, 10.026667, act.DurationS, 1e-6)
		require.Equal(t, int64(11272239), act.SizeBytes)
		require.True(t, act.Video.HasValue())
		expVideo := models.VideoStream{
			CodecName:  "h264",
			Width:      1280,
			Height:     720,
			FrameRate:  24,
			FrameCount: 240,
			DurationS:  10,
			Color: models.ColorProfile{
				Range:     "tv",
				Space:     "smpte170m",
				Transfer:  "iec61966-2-1",
				Primaries: "bt709",
			},
		}
		require.Equal(t, expVideo, act.Video.Value())
		require.True(t, act.Audio.HasValue())
		expAudio := models.AudioStream{
			CodecName:    "aac",
			SampleRate:   48000,
			ChannelCount: 2,
			DurationS:    10.026667,
		}
		require.Equal(t, expAudio, act.Audio.Value())
	})
	t.Run("fallback frame count and unknown color tags", func(t *testing.T) {
		raw := []byte(`{
			"streams": [
				{
					"codec_type": "video",
					"codec_name": "vp9",
					"width": 640,
					"height": 360,
					"avg_frame_rate": "0/0",
					"r_frame_rate": "30000/1001",
					"color_range": "unknown"
				}
			],
			"format": {
				"duration": "5.005"
			}
		}`)
		act, err := ParseProbeJson("clip.webm", raw)
		require.NoError(t, err)
		require.True(t, act.Video.HasValue())
		v := act.Video.Value()
		require.InDelta(t, 29.97003, v.FrameRate, 1e-4)
		require.Equal(t, 150, v.FrameCount)
		require.Equal(t, models.ColorProfile{}, v.Color)
		require.False(t, act.Audio.HasValue())
	})
	t.Run("invalid json", func(t *testing.T) {
		_, err := ParseProbeJson("bad.mp4", []byte("{"))
		require.Error(t, err)
	})
}

func TestResolveOutputFilePath(t *testing.T) {
	t.Run("explicit output path", func(t *testing.T) {
		act := ResolveOutputFilePath(xoptional.New("/tmp/out.mp4"), "/dir/in.mp4", "_loop")
		require.Equal(t, "/tmp/out.mp4", act)
	})
	t.Run("default suffix with extension", func(t *testing.T) {
		act := ResolveOutputFilePath(xoptional.New[string](), "/dir/video.v2.mp4", "_loop6")
		require.Equal(t, "/dir/video.v2_loop6.mp4", act)
	})
	t.Run("default suffix without extension", func(t *testing.T) {
		act := ResolveOutputFilePath(xoptional.New[string](), "/dir.v1/video", "_loop")
		require.Equal(t, "/dir.v1/video_loop.mp4", act)
	})
}

func TestColorMetadataArgs(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		act := ColorMetadataArgs(models.ColorProfile{})
		require.Empty(t, act)
	})
	t.Run("full", func(t *testing.T) {
		exp := []string{"-color_range", "tv", "-colorspace", "bt709", "-color_trc", "bt709", "-color_primaries", "bt709"}
		act := ColorMetadataArgs(models.ColorProfile{Range: "tv", Space: "bt709", Transfer: "bt709", Primaries: "bt709"})
		require.Equal(t, exp, act)
	})
}
