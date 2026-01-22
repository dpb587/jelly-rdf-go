package jellypbio

import (
	"github.com/dpb587/jelly-rdf-go/jellypb"
)

type RdfStreamWriter interface {
	WriteFrame(*jellypb.RdfStreamFrame) error
}
