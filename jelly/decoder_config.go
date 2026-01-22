package jelly

import (
	"fmt"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/rdf/blanknodes"
)

type DecoderConfig struct {
	bnStringFactory      blanknodes.StringFactory
	initialStreamOptions *jellypb.RdfStreamOptions
	initialLookupTables  *LookupTables
	maxNameTableSize     *uint32
	maxPrefixTableSize   *uint32
	maxDatatypeTableSize *uint32
}

func (b DecoderConfig) SetBlankNodeStringFactory(v blanknodes.StringFactory) DecoderConfig {
	b.bnStringFactory = v

	return b
}

func (b DecoderConfig) SetInitialStreamOptions(v *jellypb.RdfStreamOptions) DecoderConfig {
	b.initialStreamOptions = v

	return b
}

func (b DecoderConfig) SetInitialLookupTables(v LookupTables) DecoderConfig {
	b.initialLookupTables = &v

	return b
}

func (b DecoderConfig) SetMaxNameTableSize(v uint32) DecoderConfig {
	b.maxNameTableSize = &v

	return b
}

func (b DecoderConfig) SetMaxPrefixTableSize(v uint32) DecoderConfig {
	b.maxPrefixTableSize = &v

	return b
}

func (b DecoderConfig) SetMaxDatatypeTableSize(v uint32) DecoderConfig {
	b.maxDatatypeTableSize = &v

	return b
}

func (b DecoderConfig) apply(s *DecoderConfig) {
	if b.bnStringFactory != nil {
		s.bnStringFactory = b.bnStringFactory
	}

	if b.initialStreamOptions != nil {
		s.initialStreamOptions = b.initialStreamOptions
	}

	if b.initialLookupTables != nil {
		s.initialLookupTables = b.initialLookupTables
	}

	if b.maxNameTableSize != nil {
		s.maxNameTableSize = b.maxNameTableSize
	}

	if b.maxPrefixTableSize != nil {
		s.maxPrefixTableSize = b.maxPrefixTableSize
	}

	if b.maxDatatypeTableSize != nil {
		s.maxDatatypeTableSize = b.maxDatatypeTableSize
	}
}

func (b DecoderConfig) newDecoder(streamDecoder jellypbio.RdfStreamReader) (*Decoder, error) {
	d := &Decoder{
		reader:          streamDecoder,
		bnStringFactory: b.bnStringFactory,
		currentFrameIdx: -1,
		// based on spec recommendations
		maxNameTableSize:     4096,
		maxPrefixTableSize:   1024,
		maxDatatypeTableSize: 256,
	}

	if d.bnStringFactory == nil {
		d.bnStringFactory = blanknodes.NewStringFactory()
	}

	if b.maxNameTableSize != nil {
		d.maxNameTableSize = *b.maxNameTableSize

		if d.maxNameTableSize < 8 {
			return nil, fmt.Errorf("max_name_table_size: invalid value (protocol min: 8): %v", d.maxNameTableSize)
		}
	}

	if b.maxPrefixTableSize != nil {
		d.maxPrefixTableSize = *b.maxPrefixTableSize
	}

	if b.maxDatatypeTableSize != nil {
		d.maxDatatypeTableSize = *b.maxDatatypeTableSize
	}

	if b.initialStreamOptions != nil {
		err := d.processOptions(b.initialStreamOptions)
		if err != nil {
			return nil, fmt.Errorf("apply stream options: %w", err)
		}
	}

	if b.initialLookupTables != nil {
		for _, entry := range b.initialLookupTables.Names {
			if entry.ID < 1 || int(entry.ID) >= len(d.nameLookup) {
				return nil, fmt.Errorf("initial lookup tables: name id out of bounds: %d", entry.ID)
			}

			d.nameLookup[entry.ID-1] = entry.String
		}

		if d.prefixLookup != nil {
			for _, entry := range b.initialLookupTables.Prefixes {
				if entry.ID < 1 || int(entry.ID) >= len(d.prefixLookup) {
					return nil, fmt.Errorf("initial lookup tables: prefix id out of bounds: %d", entry.ID)
				}

				d.prefixLookup[entry.ID-1] = entry.String
			}
		}

		if d.datatypeLookup != nil {
			for _, entry := range b.initialLookupTables.Datatypes {
				if entry.ID < 1 || int(entry.ID) >= len(d.datatypeLookup) {
					return nil, fmt.Errorf("initial lookup tables: datatype id out of bounds: %d", entry.ID)
				}

				d.datatypeLookup[entry.ID-1] = entry.String
			}
		}
	}

	return d, nil
}
