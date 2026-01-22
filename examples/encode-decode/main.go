package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/dpb587/jelly-rdf-go/jelly"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/encoding/nquads"
	"github.com/dpb587/rdfkit-go/rdf"
)

func main() {
	ctx := context.Background()

	statement := rdf.Quad{
		Triple: rdf.Triple{
			Subject:   rdf.IRI("http://example.com/s"),
			Predicate: rdf.IRI("http://example.com/p"),
			Object:    rdf.NewBlankNode(),
		},
		GraphName: rdf.IRI("http://example.com/"),
	}

	encodedBytes := &bytes.Buffer{}

	func() {
		encoder, _ := jelly.NewEncoder(
			jellypbio.NewDelimitedRdfStreamWriter(encodedBytes),
		)
		defer encoder.Close()

		fmt.Printf("encoder.AddQuad(%#+v)\n", statement)
		_ = encoder.AddQuad(ctx, statement)
	}()

	fmt.Printf("\n")
	fmt.Printf("JELLY (base64)\n")
	fmt.Printf("%s\n", base64.StdEncoding.EncodeToString(encodedBytes.Bytes()))

	func() {
		fmt.Printf("\n")
		fmt.Printf("DECODED (nquads)\n")

		jellyDecoder, _ := jelly.NewDecoder(
			jellypbio.NewDelimitedRdfStreamReader(bytes.NewReader(encodedBytes.Bytes())),
		)
		defer jellyDecoder.Close()

		nquadsEncoder, _ := nquads.NewEncoder(os.Stdout)
		defer nquadsEncoder.Close()

		for jellyDecoder.Next() {
			_ = nquadsEncoder.AddQuad(ctx, jellyDecoder.Quad())
		}

		_ = jellyDecoder.Err()
	}()
}
