package jellypbioutil

import (
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
)

type RdfStreamFrameMapperFunc func(frame *jellypb.RdfStreamFrame) (*jellypb.RdfStreamFrame, error)

//

type RdfStreamReaderMapper struct {
	u jellypbio.RdfStreamReader
	m RdfStreamFrameMapperFunc
}

var _ jellypbio.RdfStreamReader = &RdfStreamReaderMapper{}

func NewRdfStreamReaderMapper(u jellypbio.RdfStreamReader, m RdfStreamFrameMapperFunc) jellypbio.RdfStreamReader {
	return &RdfStreamReaderMapper{
		u: u,
		m: m,
	}
}

func (r *RdfStreamReaderMapper) ReadFrame() (*jellypb.RdfStreamFrame, error) {
	frame, err := r.u.ReadFrame()
	if err != nil {
		return nil, err
	}

	return r.m(frame)
}

//

type RdfStreamWriterMapper struct {
	u jellypbio.RdfStreamWriter
	m RdfStreamFrameMapperFunc
}

var _ jellypbio.RdfStreamWriter = &RdfStreamWriterMapper{}

func NewRdfStreamWriterMapper(u jellypbio.RdfStreamWriter, m RdfStreamFrameMapperFunc) jellypbio.RdfStreamWriter {
	return &RdfStreamWriterMapper{
		u: u,
		m: m,
	}
}

func (r *RdfStreamWriterMapper) WriteFrame(frame *jellypb.RdfStreamFrame) error {
	mappedFrame, err := r.m(frame)
	if err != nil {
		return err
	}

	return r.u.WriteFrame(mappedFrame)
}
