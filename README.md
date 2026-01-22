# jelly-rdf-go

A [jelly-protobuf](https://github.com/Jelly-RDF/jelly-protobuf) serialization for Go, based on [rdfkit-go](https://github.com/dpb587/rdfkit-go).

## Usage

Refer to the code's documentation ([pkg.go.dev](https://pkg.go.dev/github.com/dpb587/jelly-rdf-go)). Below are some packages to get started with...

```go
// decoder and encoder
import "github.com/dpb587/jelly-rdf-go/jelly"

// abstraction for delimited vs flat i/o variants
import "github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
```

The [`examples` submodules](examples) demonstrates some basic use cases and starter snippets.

<details><summary><code>encode-decode$ <strong>go run .</strong></code></summary>

```
encoder.AddQuad(rdf.Quad{Triple:rdf.Triple{Subject:"http://example.com/s", Predicate:"http://example.com/p", Object:rdf.BlankNode{Identifier:rdf.bnDefault{v:1}}}, GraphName:"http://example.com/"})

JELLY (base64)
SwoOCgwQAkigH1CWAVggeAIKF1IVEhNodHRwOi8vZXhhbXBsZS5jb20vCgVKAxIBcwoFSgMSAXAKAkoACg4aDAoCCAEqAFICYjBqAA==

DECODED (nquads)
<http://example.com/s> <http://example.com/p> _:b0 <http://example.com/> .
```

</details>

The [`cmd/jelly-rdf` submodule](cmd/jelly-rdf) offers command line access to some common tasks (the [official CLI](https://github.com/jelly-RDF/cli) is better for general use). Refer to its subpackages to learn more about their implementations.

<details><summary><code>jelly-rdf$ <strong>go run . --help</strong></code></summary>

```
Usage:
  jelly-rdf [command]

Available Commands:
  completion       Generate the autocompletion script for the specified shell
  export-protojson Decode jelly file and export each frame with protojson
  export-prototext Decode jelly file and export each frame with prototext
  from-jelly       Decode jelly and re-encode using supported encoding formats
  help             Help about any command
  to-jelly         Decode supported encoding formats and encode as jelly

Flags:
  -h, --help   help for jelly-rdf

Use "jelly-rdf [command] --help" for more information about a command.
```

</details>

## Notes

* Generalized RDF and RDF-star features are not currently supported.
* Protocol Buffer files are generated from the <!--PBREF-->v1.1.3<!--/PBREF--> tag of [jelly-protobuf](https://github.com/Jelly-RDF/jelly-protobuf).

## License

[MIT License](LICENSE)
