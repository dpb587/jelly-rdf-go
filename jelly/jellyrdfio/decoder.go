package jellyrdfio

import (
	"fmt"

	"github.com/dpb587/jelly-rdf-go/jelly"
	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/encoding"
	"github.com/dpb587/rdfkit-go/rdf/blanknodes"
	"github.com/dpb587/rdfkit-go/rdfio/rdfiotypes"
)

type decoder struct{}

var _ rdfiotypes.DecoderManager = &decoder{}

func NewDecoder() rdfiotypes.DecoderManager {
	return &decoder{}
}

func (decoder) GetContentTypeIdentifier() encoding.ContentTypeIdentifier {
	return jellycontent.TypeIdentifier
}

func (decoder) NewDecoderParams() rdfiotypes.Params {
	return &decoderParams{}
}

func (decoder) NewDecoder(rr rdfiotypes.Reader, opts rdfiotypes.DecoderOptions) (*rdfiotypes.DecoderHandle, error) {
	params := &decoderParams{}

	err := rdfiotypes.LoadAndApplyParams(params, opts.Params...)
	if err != nil {
		return nil, fmt.Errorf("params: %v", err)
	}

	bnFactory := blanknodes.NewStringFactory()

	options := jelly.DecoderConfig{}.
		SetBlankNodeStringFactory(bnFactory)

	decoderio, err := jellypbio.DetectRdfStream(rr)
	if err != nil {
		return nil, fmt.Errorf("detect variant: %w", err)
	}

	allOptions, err := rdfiotypes.PatchGenericOptions([]jelly.DecoderOption{options}, opts.Patcher)
	if err != nil {
		return nil, err
	}

	decoder, err := jelly.NewDecoder(decoderio, allOptions...)
	if err != nil {
		return nil, err
	}

	return &rdfiotypes.DecoderHandle{
		Reader:            rr,
		Decoder:           decoder,
		DecoderBlankNodes: bnFactory,
	}, nil
}
