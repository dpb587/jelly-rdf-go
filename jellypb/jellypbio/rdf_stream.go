package jellypbio

// type RdfStreamVariant int

// const (
// 	RdfStreamVariantUnknown RdfStreamVariant = iota
// 	RdfStreamVariantPlain
// 	RdfStreamVariantDelimited
// )

// callers MUST include 3 bytes
func isRdfStreamDelimited(buf []byte) bool {
	// From https://github.com/Jelly-RDF/pyjelly/blob/0749534bff07906d46145bb547ac97f3296ed958/pyjelly/parse/ioutils.py#L14
	//
	// | Byte 1 | Byte 2 | Byte 3 | Result                                   |
	// |--------|--------|--------|------------------------------------------|
	// | `NN`   |  `??`  |  `??`  | Delimited                                |
	// | `0A`   |  `NN`  |  `??`  | Non-delimited                            |
	// | `0A`   |  `0A`  |  `NN`  | Delimited (size = 10)                    |
	// | `0A`   |  `0A`  |  `0A`  | Non-delimited (stream options size = 10) |

	var magic byte = 0x0A

	return buf[0] != magic || (buf[1] == magic && buf[2] != magic)
}
