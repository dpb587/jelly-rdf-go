package testsuites

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dpb587/rdfkit-go/dev/earltestingutil"
	"github.com/dpb587/rdfkit-go/encoding/turtle"
	"github.com/dpb587/rdfkit-go/ontology/earl/earliri"
	"github.com/dpb587/rdfkit-go/ontology/earl/earltesting"
	"github.com/dpb587/rdfkit-go/ontology/foaf/foafiri"
	"github.com/dpb587/rdfkit-go/ontology/rdf/rdfiri"
	"github.com/dpb587/rdfkit-go/ontology/xsd/xsdobject"
	"github.com/dpb587/rdfkit-go/rdf"
	"github.com/dpb587/rdfkit-go/rdf/rdfutil"
	"github.com/dpb587/rdfkit-go/rdfdescription"
	"github.com/dpb587/rdfkit-go/testing/testingarchive"
	"github.com/dpb587/rdfkit-go/x/rdfdescriptionstruct"
)

func Test(t *testing.T) {
	testdata := testingarchive.OpenTarGz(
		t,
		"testdata.tar.gz",
		func(v string) string {
			return "https://w3id.org/jelly/dev/tests/" + strings.TrimPrefix(v, "./test/")
		},
	)

	earlReport := earltesting.NewReportFromEnv(t).
		WithAssertor(
			rdf.IRI("#assertor"),
			rdfdescription.NewStatementsFromObjectsByPredicate(rdfutil.ObjectsByPredicate{
				rdfiri.Type_Property: rdf.ObjectValueList{
					earliri.Software_Class,
				},
				foafiri.Name_Property: rdf.ObjectValueList{
					xsdobject.String("jelly-rdf-go test suite"),
				},
				foafiri.Homepage_Property: rdf.ObjectValueList{
					rdf.IRI("https://github.com/dpb587/jelly-rdf-go/tree/main/jelly/testsuites/jelly-protobuf-test"),
				},
			})...,
		).
		WithSubject(
			rdf.IRI("#subject"),
			rdfdescription.NewStatementsFromObjectsByPredicate(rdfutil.ObjectsByPredicate{
				rdfiri.Type_Property: rdf.ObjectValueList{
					earliri.Software_Class,
					rdf.IRI("http://usefulinc.com/ns/doap#Project"),
				},
				foafiri.Name_Property: rdf.ObjectValueList{
					xsdobject.String("jelly-rdf-go/jelly"),
				},
				foafiri.Homepage_Property: rdf.ObjectValueList{
					rdf.IRI("https://pkg.go.dev/github.com/dpb587/jelly-rdf-go/jelly"),
				},
				rdf.IRI("http://usefulinc.com/ns/doap#programming-language"): rdf.ObjectValueList{
					xsdobject.String("Go"),
				},
				rdf.IRI("http://usefulinc.com/ns/doap#repository"): rdf.ObjectValueList{
					rdf.IRI("https://github.com/dpb587/jelly-rdf-go"),
				},
			})...,
		)

	earltestingutil.ReportSummaryFromEnv(t, earlReport, earltestingutil.DefaultReportSummaryOptions)

	t.Run("from_jelly", func(t *testing.T) {
		testFromJelly(t, testdata, earlReport)
	})

	t.Run("to_jelly", func(t *testing.T) {
		testToJelly(t, testdata, earlReport)
	})
}

func loadTestdataManifest(t *testing.T, manifestBytes []byte, baseIRI rdf.IRI) *Manifest {
	manifestResources := rdfdescription.NewResourceListBuilder()

	manifestDecoder, err := turtle.NewDecoder(
		bytes.NewReader(manifestBytes),
		turtle.DecoderConfig{}.
			SetDefaultBase(string(baseIRI)),
	)
	if err != nil {
		t.Fatalf("create decoder: %v", err)
	}

	defer manifestDecoder.Close()

	for manifestDecoder.Next() {
		manifestResources.Add(manifestDecoder.Triple())
	}

	if err := manifestDecoder.Err(); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}

	manifest := &Manifest{
		BaseIRI: baseIRI,
	}

	manifestResource := manifestResources.ExportResource(rdf.IRI(baseIRI+"manifest"), rdfdescription.DefaultExportResourceOptions)
	if len(manifestResource.GetResourceStatements()) == 0 {
		t.Fatalf("manifest resource not found")
	} else if err := rdfdescriptionstruct.Unmarshal(manifestResources, manifestResource, manifest); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}

	return manifest
}

type Manifest struct {
	BaseIRI rdf.IRI

	Entries rdfdescriptionstruct.Collection[ManifestEntry] `rdf:"o,p=http://www.w3.org/2001/sw/DataAccess/tests/test-manifest#entries"`
}

type ManifestEntry struct {
	ID       rdf.IRI                                  `rdf:"s"`
	Types    []rdf.IRI                                `rdf:"o,p=http://www.w3.org/1999/02/22-rdf-syntax-ns#type"`
	Name     string                                   `rdf:"o,p=http://www.w3.org/2001/sw/DataAccess/tests/test-manifest#name"`
	Requires []rdf.IRI                                `rdf:"o,p=http://www.w3.org/2001/sw/DataAccess/tests/test-manifest#requires"`
	Actions  rdfdescriptionstruct.Collection[rdf.IRI] `rdf:"o,p=http://www.w3.org/2001/sw/DataAccess/tests/test-manifest#action"`
	Results  rdfdescriptionstruct.Collection[rdf.IRI] `rdf:"o,p=http://www.w3.org/2001/sw/DataAccess/tests/test-manifest#result"`
}
