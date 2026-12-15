package models

import (
	"testing"

	"github.com/Deimvis/go-ext/go1.25/xoptional"
	"github.com/stretchr/testify/require"
)

func TestValidateLoopRequest(t *testing.T) {
	base := func() LoopRequest {
		return LoopRequest{
			InputFilePath: "in.mp4",
			Method:        LoopMethodCrossfade,
			CrossfadeS:    0.5,
			RepeatCount:   1,
			Encode:        DefaultEncodeOptions(),
		}
	}
	t.Run("valid crossfade", func(t *testing.T) {
		req := base()
		require.NoError(t, Validate(&req))
	})
	t.Run("valid pingpong", func(t *testing.T) {
		req := base()
		req.Method = LoopMethodPingPong
		req.CrossfadeS = 0
		require.NoError(t, Validate(&req))
	})
	t.Run("invalid method", func(t *testing.T) {
		req := base()
		req.Method = "unknown"
		require.Error(t, Validate(&req))
	})
	t.Run("zero repeat count", func(t *testing.T) {
		req := base()
		req.RepeatCount = 0
		require.Error(t, Validate(&req))
	})
	t.Run("non-positive crossfade", func(t *testing.T) {
		req := base()
		req.CrossfadeS = 0
		require.Error(t, Validate(&req))
	})
	t.Run("negative split", func(t *testing.T) {
		req := base()
		req.SplitS = xoptional.New(-1.0)
		require.Error(t, Validate(&req))
	})
	t.Run("invalid crf", func(t *testing.T) {
		req := base()
		req.Encode.Crf = 60
		require.Error(t, Validate(&req))
	})
}

func TestValidateRepeatRequest(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		req := RepeatRequest{
			InputFilePaths: []string{"a.mp4"},
			RepeatCount:    3,
			Encode:         DefaultEncodeOptions(),
		}
		require.NoError(t, Validate(&req))
	})
	t.Run("empty input path", func(t *testing.T) {
		req := RepeatRequest{
			InputFilePaths: []string{""},
			RepeatCount:    2,
			Encode:         DefaultEncodeOptions(),
		}
		require.Error(t, Validate(&req))
	})
	t.Run("repeat count less than one", func(t *testing.T) {
		req := RepeatRequest{
			InputFilePaths: []string{"a.mp4"},
			RepeatCount:    0,
			Encode:         DefaultEncodeOptions(),
		}
		require.Error(t, Validate(&req))
	})
}

func TestValidateFitAudioRequest(t *testing.T) {
	base := func() FitAudioRequest {
		return FitAudioRequest{
			VideoFilePaths: []string{"loop.mp4"},
			AudioFilePath:  "track.mp3",
			FitMode:        FitModeSpeedupLast,
			Encode:         DefaultEncodeOptions(),
		}
	}
	t.Run("valid", func(t *testing.T) {
		req := base()
		require.NoError(t, Validate(&req))
	})
	t.Run("invalid fit mode", func(t *testing.T) {
		req := base()
		req.FitMode = "bogus"
		require.Error(t, Validate(&req))
	})
	t.Run("negative audio start", func(t *testing.T) {
		req := base()
		req.AudioStartS = xoptional.New(-0.5)
		require.Error(t, Validate(&req))
	})
	t.Run("non-positive target duration", func(t *testing.T) {
		req := base()
		req.TargetDurationS = xoptional.New(0.0)
		require.Error(t, Validate(&req))
	})
	t.Run("negative fade out", func(t *testing.T) {
		req := base()
		req.AudioFadeOutS = -1
		require.Error(t, Validate(&req))
	})
}

func TestValidateMacosWallpaperRequest(t *testing.T) {
	base := func() MacosWallpaperRequest {
		return MacosWallpaperRequest{
			InputFilePath:          "loop6.mp4",
			IsWritingInstallScript: true,
			Encode:                 DefaultEncodeOptions(),
		}
	}
	t.Run("valid default", func(t *testing.T) {
		req := base()
		require.NoError(t, Validate(&req))
	})
	t.Run("valid explicit even dimensions", func(t *testing.T) {
		req := base()
		req.TargetWidth = xoptional.New(1920)
		req.TargetHeight = xoptional.New(1080)
		require.NoError(t, Validate(&req))
	})
	t.Run("width without height", func(t *testing.T) {
		req := base()
		req.TargetWidth = xoptional.New(1920)
		require.Error(t, Validate(&req))
	})
	t.Run("odd width", func(t *testing.T) {
		req := base()
		req.TargetWidth = xoptional.New(1921)
		req.TargetHeight = xoptional.New(1080)
		require.Error(t, Validate(&req))
	})
}

func TestValidateStaticWallpaperRequest(t *testing.T) {
	base := func() StaticWallpaperRequest {
		return StaticWallpaperRequest{
			InputFilePath: "loop6.mp4",
			Target:        StaticWallpaperTargetAll,
			FrameTimeS:    0,
			MacbookWidth:  3456,
			MacbookHeight: 2234,
			PhoneWidth:    1290,
			PhoneHeight:   2796,
			PhoneFitMode:  PhoneFitModeBlurFill,
		}
	}
	t.Run("valid", func(t *testing.T) {
		req := base()
		require.NoError(t, Validate(&req))
	})
	t.Run("invalid target", func(t *testing.T) {
		req := base()
		req.Target = "tablet"
		require.Error(t, Validate(&req))
	})
	t.Run("invalid phone fit mode", func(t *testing.T) {
		req := base()
		req.PhoneFitMode = "stretch"
		require.Error(t, Validate(&req))
	})
	t.Run("negative frame time", func(t *testing.T) {
		req := base()
		req.FrameTimeS = -0.1
		require.Error(t, Validate(&req))
	})
}

func TestValidateMacosAppRequest(t *testing.T) {
	base := func() MacosAppRequest {
		return MacosAppRequest{
			InputFilePath: "wall.mov",
			AppName:       "NewYearWallpaper",
			BundleId:      "io.deimvis.svt.newyear",
			Encode:        DefaultEncodeOptions(),
		}
	}
	t.Run("valid", func(t *testing.T) {
		req := base()
		require.NoError(t, Validate(&req))
	})
	t.Run("missing bundle id", func(t *testing.T) {
		req := base()
		req.BundleId = ""
		require.Error(t, Validate(&req))
	})
	t.Run("width without height", func(t *testing.T) {
		req := base()
		req.TargetWidth = xoptional.New(1920)
		require.Error(t, Validate(&req))
	})
}
