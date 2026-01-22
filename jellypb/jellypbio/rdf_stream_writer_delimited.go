package jellypbio

import (
	"encoding/binary"
	"io"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"google.golang.org/protobuf/proto"
)

type rdfStreamWriterDelimited struct {
	w io.Writer
}

var _ RdfStreamWriter = &rdfStreamWriterDelimited{}

func NewDelimitedRdfStreamWriter(w io.Writer) RdfStreamWriter {
	return &rdfStreamWriterDelimited{
		w: w,
	}
}

func (e *rdfStreamWriterDelimited) WriteFrame(frame *jellypb.RdfStreamFrame) error {
	data, err := proto.Marshal(frame)
	if err != nil {
		return err
	}

	buf := make([]byte, binary.MaxVarintLen64)
	bufnn := binary.PutUvarint(buf, uint64(len(data)))

	_, err = e.w.Write(buf[:bufnn])
	if err != nil {
		return err
	}

	_, err = e.w.Write(data)

	return err
}
