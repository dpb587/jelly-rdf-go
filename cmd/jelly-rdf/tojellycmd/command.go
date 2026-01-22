package tojellycmd

import (
	"context"
	"fmt"

	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/rdfkit-go/cmd/rdfkit/cmdflags"
	"github.com/dpb587/rdfkit-go/cmd/rdfkit/cmdutil"
	"github.com/dpb587/rdfkit-go/encoding/trig/trigcontent"
	"github.com/spf13/cobra"
)

func New(app *cmdutil.App) *cobra.Command {
	fIn := &cmdflags.EncodingInput{}
	fOut := &cmdflags.EncodingOutput{EncodingName: string(jellycontent.TypeIdentifier)}
	fExtraIn := []string{}

	cmd := &cobra.Command{
		Use:   "to-jelly",
		Short: "Decode supported encoding formats and encode as jelly",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			//

			bfIn, err := fIn.Open(ctx, app.Registry, &cmdflags.EncodingInputOpenOptions{
				DecoderFallbackType: trigcontent.TypeIdentifier,
			})
			if err != nil {
				return fmt.Errorf("open input: %w", err)
			}

			defer bfIn.Close()

			//

			bfOut, err := fOut.Open(ctx, app.Registry, &cmdflags.EncodingOutputOpenOptions{
				EncoderDecoderPipe: bfIn,
			})
			if err != nil {
				return fmt.Errorf("open output: %w", err)
			}

			defer bfOut.Close()

			//

			decoderQuads := bfIn.GetQuadsDecoder()
			encoderQuads := bfOut.GetQuadsEncoder()

			//

			for decoderQuads.Next() {
				if err := encoderQuads.AddQuad(ctx, decoderQuads.Quad()); err != nil {
					return fmt.Errorf("pipe: %w", err)
				}
			}

			if err := decoderQuads.Err(); err != nil {
				return fmt.Errorf("failed to decode: %w", err)
			}

			return nil
		},
	}

	flags := cmd.Flags()
	fIn.Bind(flags, "in", "i")
	fOut.BindResource(flags, "out", "o")
	fOut.BindEncoding(flags, "out", false)
	flags.StringArrayVar(&fExtraIn, "extra-in", fExtraIn, "Additional input resources to process. Frames are flushed before each input")

	cmd.SetHelpFunc(cmdutil.RegistryHelpFunc(app))

	return cmd
}
