package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"go.uber.org/fx"

	"github.com/Deimvis/showcase-video-tooling/src/media"
	"github.com/Deimvis/showcase-video-tooling/src/pipeline"
)

func runApp(ctx context.Context, invoke any) error {
	app := fx.New(
		fx.NopLogger,
		fx.Provide(
			media.NewExecRunner,
			media.NewClient,
			pipeline.NewService,
		),
		fx.Invoke(invoke),
	)
	err := app.Err()
	if err != nil {
		return unwrapFxError(err)
	}
	err = app.Start(ctx)
	if err != nil {
		return err
	}
	return app.Stop(ctx)
}

func unwrapFxError(err error) error {
	for {
		unwrapped, ok := err.(interface{ Unwrap() error })
		if !ok {
			return err
		}
		inner := unwrapped.Unwrap()
		if inner == nil {
			return err
		}
		err = inner
	}
}

func printJson(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(v)
	if err != nil {
		return fmt.Errorf("encode json output: %w", err)
	}
	return nil
}
