package jellyrdfio

import (
	"github.com/dpb587/rdfkit-go/rdfio/rdfiotypes"
)

type decoderParams struct{}

var _ rdfiotypes.Params = &decoderParams{}

func (f *decoderParams) NewParamsCollection() rdfiotypes.ParamsCollection {
	return rdfiotypes.ParamsCollection{}
}

func (f *decoderParams) ApplyDefaults() {}
