package fromjellycmd

import (
	"context"
	"fmt"

	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/rdfkit-go/cmd/rdfkit/cmdflags"
	"github.com/dpb587/rdfkit-go/cmd/rdfkit/cmdutil"
	"github.com/dpb587/rdfkit-go/encoding/nquads/nquadscontent"
	"github.com/spf13/cobra"
)

func New(app *cmdutil.App) *cobra.Command {
	fIn := &cmdflags.EncodingInput{EncodingName: string(jellycontent.TypeIdentifier)}
	fOut := &cmdflags.EncodingOutput{}

	cmd := &cobra.Command{
		Use:   "from-jelly",
		Short: "Decode jelly and re-encode using supported encoding formats",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			//

			bfIn, err := fIn.Open(ctx, app.Registry, nil)
			if err != nil {
				return fmt.Errorf("open input: %w", err)
			}

			defer bfIn.Close()

			//

			bfOut, err := fOut.Open(ctx, app.Registry, &cmdflags.EncodingOutputOpenOptions{
				EncoderDecoderPipe:  bfIn,
				EncoderFallbackType: nquadscontent.TypeIdentifier,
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
	fIn.BindResource(flags, "in", "i")
	fIn.BindEncoding(flags, "in", false)
	fOut.Bind(flags, "out", "o")

	cmd.SetHelpFunc(cmdutil.RegistryHelpFunc(app))

	return cmd
}
