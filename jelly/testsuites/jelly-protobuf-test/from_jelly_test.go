package testsuites

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/dpb587/jelly-rdf-go/jelly"
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio/jellypbioutil"
	"github.com/dpb587/rdfkit-go/encoding/nquads"
	"github.com/dpb587/rdfkit-go/ontology/earl/earliri"
	"github.com/dpb587/rdfkit-go/ontology/earl/earltesting"
	"github.com/dpb587/rdfkit-go/rdf"
	"github.com/dpb587/rdfkit-go/rdf/quads"
	"github.com/dpb587/rdfkit-go/testing/testingarchive"
	"github.com/dpb587/rdfkit-go/testing/testingassert"
)

func testFromJelly(t *testing.T, testdata testingarchive.Archive, earlReport earltesting.ReportScope) {
	baseIRI := rdf.IRI("https://w3id.org/jelly/dev/tests/rdf/from_jelly/")
	testdataManifest := loadTestdataManifest(t, testdata.GetFileBytes(t, string(baseIRI)+"manifest.ttl"), baseIRI)

	for _, test := range testdataManifest.Entries {
		t.Run(string(test.ID), func(t *testing.T) {
			tAssertion := earlReport.NewAssertion(t, test.ID)

			if slices.Contains(test.Requires, rdf.IRI("https://w3id.org/jelly/dev/tests/vocab#requirementRdfStar")) {
				tAssertion.Logf("RDF-star not supported")
				tAssertion.Skip(earliri.Inapplicable_NotApplicable)
			} else if slices.Contains(test.Requires, rdf.IRI("https://w3id.org/jelly/dev/tests/vocab#requirementGeneralizedRdf")) {
				tAssertion.Logf("Generalized RDF not supported")
				tAssertion.Skip(earliri.Inapplicable_NotApplicable)
			}

			executeAction := func() ([]rdf.QuadList, error) {
				jellyData := testdata.GetFileBytes(t, string(test.Actions[0]))

				quadsEachFrame := []rdf.QuadList{}

				streamDecoder, err := jellypbio.DetectRdfStream(bytes.NewReader(jellyData))
				if err != nil {
					return nil, fmt.Errorf("detect stream: %w", err)
				}

				decoder, err := jelly.NewDecoder(
					jellypbioutil.NewRdfStreamReaderMapper(
						streamDecoder,
						func(frame *jellypb.RdfStreamFrame) (*jellypb.RdfStreamFrame, error) {
							quadsEachFrame = append(quadsEachFrame, rdf.QuadList{})

							return frame, nil
						},
					),
				)
				if err != nil {
					return nil, fmt.Errorf("create decoder: %w", err)
				}

				defer decoder.Close()

				for decoder.Next() {
					quadsEachFrame[len(quadsEachFrame)-1] = append(quadsEachFrame[len(quadsEachFrame)-1], decoder.Quad())
				}

				if err := decoder.Err(); err != nil {
					return nil, fmt.Errorf("decode jelly: %w", err)
				}

				return quadsEachFrame, nil
			}

			if slices.Contains(test.Types, rdf.IRI("https://w3id.org/jelly/dev/tests/vocab#TestPositive")) {
				actualQuadsEachFrame, err := executeAction()
				if err != nil {
					tAssertion.Fatalf("test failed: %v", err)
				}

				if len(test.Results) != len(actualQuadsEachFrame) {
					tAssertion.Fatalf("frame count mismatch: expected %d frames, got %d frames", len(test.Results), len(actualQuadsEachFrame))
				}

				for resultIdx, result := range test.Results {
					expectedData := testdata.GetFileBytes(t, string(result))

					expectedQuads, err := quads.CollectErr(nquads.NewDecoder(
						bytes.NewReader(expectedData),
					))
					if err != nil {
						tAssertion.Fatalf("frame %d: decode expected nquads: %v", resultIdx, err)
					}

					testingassert.IsomorphicDatasets(t.Context(), tAssertion, expectedQuads, actualQuadsEachFrame[resultIdx])
				}
			} else if slices.Contains(test.Types, rdf.IRI("https://w3id.org/jelly/dev/tests/vocab#TestNegative")) {
				_, err := executeAction()
				if err == nil {
					tAssertion.Fatalf("expected error, but got none")
				} else {
					tAssertion.Logf("error (expected): %v", err)
				}
			} else {
				tAssertion.Fatalf("unknown test type for %s", test.Name)
			}
		})
	}
}
