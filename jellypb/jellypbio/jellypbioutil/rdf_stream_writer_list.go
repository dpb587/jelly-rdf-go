package jellypbioutil

import (
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
)

type rdfStreamWriterList struct {
	frames []*jellypb.RdfStreamFrame
}

var _ jellypbio.RdfStreamWriter = &rdfStreamWriterList{}

func NewListRdfStreamWriter(frames []*jellypb.RdfStreamFrame) jellypbio.RdfStreamWriter {
	return &rdfStreamWriterList{
		frames: frames,
	}
}

func (d *rdfStreamWriterList) WriteFrame(frame *jellypb.RdfStreamFrame) error {
	d.frames = append(d.frames, frame)

	return nil
}
