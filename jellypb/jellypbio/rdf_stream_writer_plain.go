package jellypbio

import (
	"io"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"google.golang.org/protobuf/proto"
)

type rdfStreamWriterPlain struct {
	w      io.Writer
	closed bool
}

var _ RdfStreamWriter = &rdfStreamWriterPlain{}

func NewPlainRdfStreamWriter(w io.Writer) RdfStreamWriter {
	return &rdfStreamWriterPlain{
		w: w,
	}
}

func (e *rdfStreamWriterPlain) WriteFrame(frame *jellypb.RdfStreamFrame) error {
	if e.closed {
		return io.ErrClosedPipe
	}

	data, err := proto.Marshal(frame)
	if err != nil {
		return err
	}

	_, err = e.w.Write(data)
	if err != nil {
		return err
	}

	e.closed = true

	return nil
}
