package jellypbio

import (
	"bufio"
	"io"

	"github.com/dpb587/jelly-rdf-go/jellypb"
)

type RdfStreamReader interface {
	ReadFrame() (*jellypb.RdfStreamFrame, error)
}

//

func DetectRdfStream(r io.Reader) (RdfStreamReader, error) {
	rb := bufio.NewReader(r)

	peek, err := rb.Peek(3)
	if err != nil {
		return nil, err
	}

	if isRdfStreamDelimited(peek) {
		return NewDelimitedRdfStreamReader(rb), nil
	}

	return NewPlainRdfStreamReader(rb), nil
}
