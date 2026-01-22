package jellycontent

import "github.com/dpb587/rdfkit-go/encoding"

const TypeIdentifier encoding.ContentTypeIdentifier = "io.github.jelly-rdf.jelly-protobuf.rdf"

var DefaultContentMetadata = encoding.ContentMetadata{
	FileExt: ".jelly",
	MediaType: encoding.ContentMediaType{
		Type:    "application",
		Subtype: "x-jelly-rdf",
	},
}
