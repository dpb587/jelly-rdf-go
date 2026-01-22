package jellyrdfio

import (
	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/rdfkit-go/rdfio/rdfiotypes"
)

var PatchRegistry = rdfiotypes.RegistryMapperFunc(func(r rdfiotypes.Registry) rdfiotypes.Registry {
	r.Aliases["jelly"] = jellycontent.TypeIdentifier

	r.MediaTypes["application/x-jelly-rdf"] = jellycontent.TypeIdentifier

	r.FileExts[".jelly"] = jellycontent.TypeIdentifier

	r.EncoderManagers[jellycontent.TypeIdentifier] = NewEncoder()
	r.DecoderManagers[jellycontent.TypeIdentifier] = NewDecoder()

	return r
})
