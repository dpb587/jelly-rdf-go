package jellyrdfio

import (
	"fmt"

	"github.com/dpb587/jelly-rdf-go/jelly"
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/kvstrings-go/kvstrings"
)

func GetEncoderParamsFromOptions(opts *jellypb.RdfStreamOptions) (kvstrings.KeyValueList, error) {
	if opts == nil {
		return nil, nil
	}

	params := encoderParams{}

	if len(opts.StreamName) > 0 {
		params.OptionsStreamName = &opts.StreamName
	}

	switch opts.PhysicalType {
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_UNSPECIFIED:
		// ignore
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS:
		physicalType := "QUADS"
		params.OptionsPhysicalType = &physicalType
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_TRIPLES:
		physicalType := "TRIPLES"
		params.OptionsPhysicalType = &physicalType
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_GRAPHS:
		physicalType := "GRAPHS"
		params.OptionsPhysicalType = &physicalType
	default:
		return nil, fmt.Errorf("unsupported physical type: %v", opts.PhysicalType)
	}

	if opts.GeneralizedStatements {
		return nil, jelly.ErrFeatureNotSupportedGeneralizedStatements
	}

	if opts.RdfStar {
		return nil, jelly.ErrFeatureNotSupportedRdfStar
	}

	if opts.MaxNameTableSize != 0 {
		params.OptionsMaxNameTableSize = &opts.MaxNameTableSize
	}

	if opts.MaxPrefixTableSize != 0 {
		params.OptionsMaxPrefixTableSize = &opts.MaxPrefixTableSize
	}

	if opts.MaxDatatypeTableSize != 0 {
		params.OptionsMaxDatatypeTableSize = &opts.MaxDatatypeTableSize
	}

	switch opts.LogicalType {
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_UNSPECIFIED:
		// ignore
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_FLAT_TRIPLES:
		logicalType := "FLAT_TRIPLES"
		params.OptionsLogicalType = &logicalType
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_FLAT_QUADS:
		logicalType := "FLAT_QUADS"
		params.OptionsLogicalType = &logicalType
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_GRAPHS:
		logicalType := "GRAPHS"
		params.OptionsLogicalType = &logicalType
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_DATASETS:
		logicalType := "DATASETS"
		params.OptionsLogicalType = &logicalType
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_SUBJECT_GRAPHS:
		logicalType := "SUBJECT_GRAPHS"
		params.OptionsLogicalType = &logicalType
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_NAMED_GRAPHS:
		logicalType := "NAMED_GRAPHS"
		params.OptionsLogicalType = &logicalType
	case jellypb.LogicalStreamType_LOGICAL_STREAM_TYPE_TIMESTAMPED_NAMED_GRAPHS:
		logicalType := "TIMESTAMPED_NAMED_GRAPHS"
		params.OptionsLogicalType = &logicalType
	default:
		return nil, fmt.Errorf("unsupported logical type: %v", opts.LogicalType)
	}

	if opts.Version != 0 {
		params.OptionsVersion = &opts.Version
	}

	exported, err := params.NewParamsCollection().ExportKeyValues()
	if err != nil {
		return nil, fmt.Errorf("export params: %w", err)
	}

	return exported, nil
}
