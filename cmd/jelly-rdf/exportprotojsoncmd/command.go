package exportprotojsoncmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/cmd/rdfkit/cmdflags"
	"github.com/dpb587/rdfkit-go/cmd/rdfkit/cmdutil"
	"github.com/dpb587/rdfkit-go/rdfio/rdfiotypes"
	"github.com/spf13/cobra"
)

func New(app *cmdutil.App) *cobra.Command {
	fIn := &cmdflags.EncodingInput{EncodingName: string(jellycontent.TypeIdentifier)}
	fOut := &cmdflags.EncodingOutput{}

	cmd := &cobra.Command{
		Use:   "export-protojson",
		Short: "Decode jelly file and export each frame with protojson",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			//

			bfIn, err := app.Registry.OpenReader(ctx, rdfiotypes.ReaderOptions{
				Name:   fIn.ResourceName,
				Params: fIn.ResourceParams,
			})
			if err != nil {
				return fmt.Errorf("open input: %w", err)
			}

			defer bfIn.Close()

			jellypbioDecoder, err := jellypbio.DetectRdfStream(bfIn)
			if err != nil {
				return fmt.Errorf("detect jellypb input: %w", err)
			}

			//

			bfOut, err := app.Registry.OpenWriter(ctx, rdfiotypes.WriterOptions{
				Name:   fOut.ResourceName,
				Params: fOut.ResourceParams,
			})
			if err != nil {
				return fmt.Errorf("output: %v", err)
			}

			defer bfOut.Close()

			//

			encoder := json.NewEncoder(bfOut)
			encoder.SetEscapeHTML(false)

			//

			for {
				frame, err := jellypbioDecoder.ReadFrame()
				if err != nil {
					if errors.Is(err, io.EOF) {
						break
					}

					return fmt.Errorf("read frame: %w", err)
				}

				err = encoder.Encode(frame)
				if err != nil {
					return fmt.Errorf("encode frame: %w", err)
				}
			}

			return nil
		},
	}

	flags := cmd.Flags()
	fIn.BindResource(flags, "in", "i")
	fIn.BindEncoding(flags, "in", false)
	fOut.Bind(flags, "out", "o")

	return cmd
}
