package jellyrdfio

import (
	"fmt"
	"os"

	"github.com/dpb587/jelly-rdf-go/jelly"
	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio/jellypbioutil"
	"github.com/dpb587/rdfkit-go/encoding"
	"github.com/dpb587/rdfkit-go/rdfio/rdfiotypes"
)

type encoder struct{}

var _ rdfiotypes.EncoderManager = &encoder{}

func NewEncoder() rdfiotypes.EncoderManager {
	return &encoder{}
}

func (encoder) GetContentTypeIdentifier() encoding.ContentTypeIdentifier {
	return jellycontent.TypeIdentifier
}

func (encoder) NewEncoderParams() rdfiotypes.Params {
	return &encoderParams{}
}

func (encoder) NewEncoder(ww rdfiotypes.Writer, opts rdfiotypes.EncoderOptions) (*rdfiotypes.EncoderHandle, error) {
	params := &encoderParams{}

	err := rdfiotypes.LoadAndApplyParams(params, opts.Params...)
	if err != nil {
		return nil, fmt.Errorf("params: %v", err)
	}

	options := jelly.EncoderConfig{}

	if bnStringProvider := rdfiotypes.PropagateDecoderPipeBlankNodeStringProvider(opts.DecoderPipe); bnStringProvider != nil {
		options = options.SetBlankNodeStringProvider(bnStringProvider)
	}

	if params.MaxRowsPerFrame != nil {
		options = options.SetMaxRowsPerFrame(*params.MaxRowsPerFrame)
	}

	var streamOptions *jellypb.RdfStreamOptions

	if params.OptionsFile != nil {
		err := func() error {
			fh, err := os.OpenFile(*params.OptionsFile, os.O_RDONLY, 0)
			if err != nil {
				return fmt.Errorf("open: %v", err)
			}

			defer fh.Close()

			decoderio, err := jellypbio.DetectRdfStream(fh)
			if err != nil {
				return fmt.Errorf("detect variant: %v", err)
			}

			frames, err := jellypbioutil.CollectRdfStreamFrames(decoderio)
			if err != nil {
				return fmt.Errorf("collect frames: %v", err)
			} else if len(frames) == 0 {
				return fmt.Errorf("no frames found in options file")
			}

			streamOptions = frames[0].Rows[0].Row.(*jellypb.RdfStreamRow_Options).Options

			return nil
		}()
		if err != nil {
			return nil, fmt.Errorf("params: key[optionsFile]: %w", err)
		}
	}

	if params.OptionsMaxNameTableSize != nil || params.OptionsMaxPrefixTableSize != nil ||
		params.OptionsMaxDatatypeTableSize != nil || params.OptionsPhysicalType != nil ||
		params.OptionsLogicalType != nil || params.OptionsVersion != nil {
		if streamOptions == nil {
			streamOptions = &jellypb.RdfStreamOptions{
				MaxNameTableSize: 8,
				// not using any of the version 2 features in this default configuration
				// https://jelly-rdf.github.io/dev/specification/serialization/#versioning
				Version: 1,
			}
		}

		if params.OptionsStreamName != nil {
			streamOptions.StreamName = *params.OptionsStreamName
		}

		if params.OptionsMaxNameTableSize != nil {
			streamOptions.MaxNameTableSize = *params.OptionsMaxNameTableSize
		}

		if params.OptionsMaxPrefixTableSize != nil {
			streamOptions.MaxPrefixTableSize = *params.OptionsMaxPrefixTableSize
		}

		if params.OptionsMaxDatatypeTableSize != nil {
			streamOptions.MaxDatatypeTableSize = *params.OptionsMaxDatatypeTableSize
		}

		if params.OptionsPhysicalType != nil {
			value, ok := jellypb.PhysicalStreamType_value["PHYSICAL_STREAM_TYPE_"+*params.OptionsPhysicalType]
			if !ok {
				return nil, fmt.Errorf("params: key[options.physicalType]: invalid value %q", *params.OptionsPhysicalType)
			}

			streamOptions.PhysicalType = jellypb.PhysicalStreamType(value)
		}

		if params.OptionsLogicalType != nil {
			value, ok := jellypb.LogicalStreamType_value["LogicalStreamType_LOGICAL_STREAM_TYPE_"+*params.OptionsLogicalType]
			if !ok {
				return nil, fmt.Errorf("params: key[options.logicalType]: invalid value %q", *params.OptionsLogicalType)
			}

			streamOptions.LogicalType = jellypb.LogicalStreamType(value)
		}

		if params.OptionsVersion != nil {
			streamOptions.Version = *params.OptionsVersion
		}
	}

	if streamOptions != nil {
		options = options.SetStreamOptions(streamOptions)
	}

	allOptions, err := rdfiotypes.PatchGenericOptions([]jelly.EncoderOption{options}, opts.Patcher)
	if err != nil {
		return nil, err
	}

	var encoderio jellypbio.RdfStreamWriter

	if params.Delimited != nil && *params.Delimited {
		encoderio = jellypbio.NewDelimitedRdfStreamWriter(ww)
	} else {
		encoderio = jellypbio.NewPlainRdfStreamWriter(ww)
	}

	encoder, err := jelly.NewEncoder(encoderio, allOptions...)
	if err != nil {
		return nil, err
	}

	return &rdfiotypes.EncoderHandle{
		Writer:  ww,
		Encoder: encoder,
	}, nil
}
