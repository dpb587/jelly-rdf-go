package jellypbioutil

import (
	"io"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
)

type rdfStreamReaderList struct {
	frames []*jellypb.RdfStreamFrame
}

var _ jellypbio.RdfStreamReader = &rdfStreamReaderList{}

func NewListRdfStreamReader(frames []*jellypb.RdfStreamFrame) jellypbio.RdfStreamReader {
	return &rdfStreamReaderList{
		frames: frames,
	}
}

func (d *rdfStreamReaderList) ReadFrame() (*jellypb.RdfStreamFrame, error) {
	if len(d.frames) == 0 {
		return nil, io.EOF
	}

	frame := d.frames[0]
	d.frames = d.frames[1:]

	return frame, nil
}
