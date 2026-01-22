package jellyrdfio

import (
	"github.com/dpb587/kvstrings-go/kvstrings/kvref"
	"github.com/dpb587/rdfkit-go/rdfio/rdfiotypes"
)

type encoderParams struct {
	Delimited                   *bool
	MaxRowsPerFrame             *int
	OptionsFile                 *string
	OptionsStreamName           *string
	OptionsMaxNameTableSize     *uint32
	OptionsMaxPrefixTableSize   *uint32
	OptionsMaxDatatypeTableSize *uint32
	OptionsPhysicalType         *string
	OptionsLogicalType          *string
	OptionsVersion              *uint32
}

var _ rdfiotypes.Params = &encoderParams{}

func (f *encoderParams) NewParamsCollection() rdfiotypes.ParamsCollection {
	return rdfiotypes.ParamsCollection{
		"delimited": kvref.BoolPtr(&f.Delimited, rdfiotypes.ParamMeta{
			Usage: "Write delimited frames (vs plain, single frame)",
		}),
		"maxRowsPerFrame": kvref.IntPtr(&f.MaxRowsPerFrame, rdfiotypes.ParamMeta{
			Usage: "Maximum number of rows per frame",
		}),
		"optionsFile": kvref.StringPtr(&f.OptionsFile, rdfiotypes.ParamMeta{
			Usage: "Load stream options from a Jelly file",
		}),
		"options.streamName": kvref.StringPtr(&f.OptionsStreamName, rdfiotypes.ParamMeta{
			Usage: "Name of the stream",
		}),
		"options.maxNameTableSize": kvref.Uint32Ptr(&f.OptionsMaxNameTableSize, rdfiotypes.ParamMeta{
			Usage: "Maximum size of the name table",
		}),
		"options.maxPrefixTableSize": kvref.Uint32Ptr(&f.OptionsMaxPrefixTableSize, rdfiotypes.ParamMeta{
			Usage: "Maximum size of the prefix table",
		}),
		"options.maxDatatypeTableSize": kvref.Uint32Ptr(&f.OptionsMaxDatatypeTableSize, rdfiotypes.ParamMeta{
			Usage: "Maximum size of the datatype table",
		}),
		"options.physicalType": kvref.StringPtr(&f.OptionsPhysicalType, rdfiotypes.ParamMeta{
			Usage: "Physical stream type",
			ValueEnums: []string{
				"TRIPLES",
				"QUADS",
				"GRAPHS",
			},
		}),
		"options.logicalType": kvref.StringPtr(&f.OptionsLogicalType, rdfiotypes.ParamMeta{
			Usage: "Logical stream type",
			ValueEnums: []string{
				"FLAT_TRIPLES",
				"FLAT_QUADS",
				"GRAPHS",
				"DATASETS",
				"SUBJECT_GRAPHS",
				"NAMED_GRAPHS",
				"TIMESTAMPED_NAMED_GRAPHS",
			},
		}),
		"options.version": kvref.Uint32Ptr(&f.OptionsVersion, rdfiotypes.ParamMeta{
			Usage: "Stream protocol version",
		}),
	}
}

func (f *encoderParams) ApplyDefaults() {
	if f.Delimited == nil {
		defaultDelimited := false
		f.Delimited = &defaultDelimited
	}
}
