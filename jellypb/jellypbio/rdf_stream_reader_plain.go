package jellypbio

import (
	"fmt"
	"io"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"google.golang.org/protobuf/proto"
)

type rdfStreamReaderPlain struct {
	r   io.Reader
	err error
}

var _ RdfStreamReader = &rdfStreamReaderPlain{}

func NewPlainRdfStreamReader(r io.Reader) RdfStreamReader {
	return &rdfStreamReaderPlain{
		r: r,
	}
}

func (d *rdfStreamReaderPlain) ReadFrame() (*jellypb.RdfStreamFrame, error) {
	if d.err != nil {
		return nil, d.err
	}

	data, err := io.ReadAll(d.r)
	if err != nil {
		d.err = fmt.Errorf("read: %v", err)

		return nil, d.err
	}

	frame := &jellypb.RdfStreamFrame{}
	if err := proto.Unmarshal(data, frame); err != nil {
		d.err = fmt.Errorf("unmarshal: %v", err)

		return nil, d.err
	}

	d.err = io.EOF

	return frame, nil
}
