package jelly

import (
	"fmt"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/rdf/blanknodes"
	orderedmap "github.com/wk8/go-ordered-map/v2"
)

type EncoderConfig_WriteStreamOptions int

const (
	EncoderConfig_WriteStreamOptions_FIRST_FRAME EncoderConfig_WriteStreamOptions = iota
	// EncoderConfig_WriteStreamOptions_EVERY_FRAME
	EncoderConfig_WriteStreamOptions_NEVER
)

type EncoderConfig struct {
	bnStringProvider   blanknodes.StringProvider
	streamOptions      *jellypb.RdfStreamOptions
	writeStreamOptions *EncoderConfig_WriteStreamOptions
	maxRowsPerFrame    *int
}

func (b EncoderConfig) SetBlankNodeStringProvider(v blanknodes.StringProvider) EncoderConfig {
	b.bnStringProvider = v

	return b
}

func (b EncoderConfig) SetStreamOptions(v *jellypb.RdfStreamOptions) EncoderConfig {
	b.streamOptions = v

	return b
}

func (b EncoderConfig) SetWriteStreamOptions(v EncoderConfig_WriteStreamOptions) EncoderConfig {
	b.writeStreamOptions = &v

	return b
}

func (b EncoderConfig) SetMaxRowsPerFrame(v int) EncoderConfig {
	b.maxRowsPerFrame = &v

	return b
}

func (b EncoderConfig) apply(s *EncoderConfig) {
	if b.bnStringProvider != nil {
		s.bnStringProvider = b.bnStringProvider
	}

	if b.streamOptions != nil {
		s.streamOptions = b.streamOptions
	}

	if b.writeStreamOptions != nil {
		s.writeStreamOptions = b.writeStreamOptions
	}

	if b.maxRowsPerFrame != nil {
		s.maxRowsPerFrame = b.maxRowsPerFrame
	}
}

func (b EncoderConfig) newEncoder(streamEncoder jellypbio.RdfStreamWriter) (*Encoder, error) {
	e := &Encoder{
		streamEncoder:    streamEncoder,
		bnStringProvider: b.bnStringProvider,
		writeOptions:     EncoderConfig_WriteStreamOptions_FIRST_FRAME,
		currentFrameIdx:  -1,
	}

	if e.bnStringProvider == nil {
		e.bnStringProvider = blanknodes.NewInt64StringProvider("b%d")
	}

	if b.maxRowsPerFrame != nil {
		e.maxRowsPerFrame = *b.maxRowsPerFrame
	}

	if b.streamOptions != nil {
		e.options = b.streamOptions

		if e.options.MaxNameTableSize < 8 {
			return nil, fmt.Errorf("max_name_table_size must be at least 8, but got %d", e.options.MaxNameTableSize)
		}
	} else {
		e.options = &jellypb.RdfStreamOptions{
			Version:      2,
			PhysicalType: jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS,
			// https://github.com/Jelly-RDF/pyjelly/blob/0749534bff07906d46145bb547ac97f3296ed958/pyjelly/options.py#L23-L25
			MaxNameTableSize:     4000,
			MaxPrefixTableSize:   150,
			MaxDatatypeTableSize: 32,
		}
	}

	e.nameLookup = orderedmap.New[string, uint32]()

	if e.options.MaxPrefixTableSize > 0 {
		e.prefixLookup = orderedmap.New[string, uint32]()
	}

	if e.options.MaxDatatypeTableSize > 0 {
		e.datatypeLookup = orderedmap.New[string, uint32]()
	}

	e.openNewFrame()

	return e, nil
}
