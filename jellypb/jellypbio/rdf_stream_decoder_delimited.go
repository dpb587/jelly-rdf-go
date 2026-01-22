package jellypbio

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"google.golang.org/protobuf/proto"
)

type rdfStreamReaderDelimited struct {
	r   *bufio.Reader
	err error
}

var _ RdfStreamReader = &rdfStreamReaderDelimited{}

func NewDelimitedRdfStreamReader(r io.Reader) RdfStreamReader {
	return &rdfStreamReaderDelimited{
		r: bufio.NewReader(r),
	}
}

func (d *rdfStreamReaderDelimited) ReadFrame() (*jellypb.RdfStreamFrame, error) {
	if d.err != nil {
		return nil, d.err
	}

	length, err := binary.ReadUvarint(d.r)
	if err != nil {
		if errors.Is(err, io.EOF) {
			d.err = err
		} else {
			d.err = fmt.Errorf("read size: %v", err)
		}

		return nil, d.err
	}

	data := make([]byte, length)

	_, err = io.ReadFull(d.r, data)
	if err != nil {
		d.err = fmt.Errorf("read: %v", err)

		return nil, d.err
	}

	frame := &jellypb.RdfStreamFrame{}
	if err := proto.Unmarshal(data, frame); err != nil {
		d.err = fmt.Errorf("unmarshal: %v", err)

		return nil, d.err
	}

	return frame, nil
}
