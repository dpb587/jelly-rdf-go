package testsuites

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/dpb587/jelly-rdf-go/jelly"
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio/jellypbioutil"
	"github.com/dpb587/rdfkit-go/encoding/nquads"
	"github.com/dpb587/rdfkit-go/ontology/earl/earliri"
	"github.com/dpb587/rdfkit-go/ontology/earl/earltesting"
	"github.com/dpb587/rdfkit-go/rdf"
	"github.com/dpb587/rdfkit-go/rdf/blanknodes"
	"github.com/dpb587/rdfkit-go/rdf/quads"
	"github.com/dpb587/rdfkit-go/testing/testingarchive"
	"github.com/dpb587/rdfkit-go/testing/testingassert"
)

func testToJelly(t *testing.T, testdata testingarchive.Archive, earlReport earltesting.ReportScope) {
	baseIRI := rdf.IRI("https://w3id.org/jelly/dev/tests/rdf/to_jelly/")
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

			executeAction := func(ctx context.Context) ([]byte, error) {
				frames, err := jellypbioutil.CollectRdfStreamFrames(jellypbio.NewDelimitedRdfStreamReader(
					bytes.NewReader(testdata.GetFileBytes(t, string(test.Actions[0]))),
				))
				if err != nil {
					return nil, fmt.Errorf("decode stream options frames: %w", err)
				}

				var output bytes.Buffer

				encoder, err := jelly.NewEncoder(
					jellypbio.NewDelimitedRdfStreamWriter(&output),
					jelly.EncoderConfig{}.
						SetStreamOptions(frames[0].Rows[0].Row.(*jellypb.RdfStreamRow_Options).Options),
				)
				if err != nil {
					return nil, fmt.Errorf("create encoder: %w", err)
				}

				// shared blank nodes across inputs
				bnodeManager := blanknodes.NewStringFactory()

				for i := 1; i < len(test.Actions); i++ {
					if i > 1 {
						if err := encoder.FlushFrame(); err != nil {
							return nil, fmt.Errorf("flush frame: %w", err)
						}
					}

					inputData := testdata.GetFileBytes(t, string(test.Actions[i]))
					nqDecoder, err := nquads.NewDecoder(
						bytes.NewReader(inputData),
						nquads.DecoderConfig{}.
							SetBlankNodeStringFactory(bnodeManager))
					if err != nil {
						return nil, fmt.Errorf("create nquads decoder: %w", err)
					}

					for nqDecoder.Next() {
						err := encoder.AddQuad(ctx, nqDecoder.Quad())
						if err != nil {
							return nil, fmt.Errorf("encode quad: %w", err)
						}
					}

					if err := nqDecoder.Err(); err != nil {
						return nil, fmt.Errorf("decode nquads: %w", err)
					}
				}

				if err := encoder.Close(); err != nil {
					return nil, fmt.Errorf("close encoder: %w", err)
				}

				return output.Bytes(), nil
			}

			if slices.Contains(test.Types, rdf.IRI("https://w3id.org/jelly/dev/tests/vocab#TestPositive")) {
				actualJelly, err := executeAction(t.Context())
				if err != nil {
					tAssertion.Fatalf("test failed: %v", err)
				}

				//

				actualStreamDecoder, err := jellypbio.DetectRdfStream(bytes.NewReader(actualJelly))
				if err != nil {
					tAssertion.Fatalf("detect actual stream: %v", err)
				}

				actualQuads, err := quads.CollectErr(jelly.NewDecoder(actualStreamDecoder))
				if err != nil {
					tAssertion.Fatalf("collect actual quads: %v", err)
				}

				//

				expectedJelly := testdata.GetFileBytes(t, string(test.Results[0]))

				expectedStreamDecoder, err := jellypbio.DetectRdfStream(bytes.NewReader(expectedJelly))
				if err != nil {
					tAssertion.Fatalf("detect expected stream: %v", err)
				}

				expectedQuads, err := quads.CollectErr(jelly.NewDecoder(expectedStreamDecoder))
				if err != nil {
					tAssertion.Fatalf("collect expected quads: %v", err)
				}

				//

				testingassert.IsomorphicDatasets(t.Context(), tAssertion, expectedQuads, actualQuads)

				// Additionally validate using the official jelly-cli tool, similar to pyjelly's approach
				validateWithJellyCLI(t, actualJelly, test)
			} else if slices.Contains(test.Types, rdf.IRI("https://w3id.org/jelly/dev/tests/vocab#TestNegative")) {
				_, err := executeAction(t.Context())
				if err == nil {
					tAssertion.Fatalf("expected error, but got none")
				} else {
					t.Logf("error (expected): %v", err)
				}
			} else {
				tAssertion.Fatalf("unknown test type for %s", test.Name)
			}
		})
	}
}

// based on https://github.com/Jelly-RDF/pyjelly/blob/fbfdb11af9ab0b114bbc649c21aa5f770e239850/tests/conformance_tests/test_rdf/test_serialize.py#L229
func validateWithJellyCLI(t *testing.T, jellyOutput []byte, test ManifestEntry) {
	testdataDir := os.Getenv("TESTING_JELLY_CLI_VALIDATE_TESTDATA_DIR")
	if len(testdataDir) == 0 {
		return
	}

	baseIRI := "https://w3id.org/jelly/dev/tests/"

	tmpFile, err := os.CreateTemp("", "testing-*.jelly")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}

	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(jellyOutput); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	tmpFile.Close()

	optionsPath := filepath.Join(testdataDir, "test", strings.TrimPrefix(string(test.Actions[0]), baseIRI))

	for frameIdx, inputFile := range test.Actions[1:] {
		args := []string{
			"rdf", "validate",
			tmpFile.Name(),
			"--options-file", optionsPath,
			"--compare-ordered",
			"--compare-frame-indices", strconv.Itoa(frameIdx),
			"--compare-to-rdf-file", filepath.Join(testdataDir, "test", strings.TrimPrefix(string(inputFile), baseIRI)),
		}

		cmd := exec.Command("jelly-cli", args...)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("Command: %s %s", "jelly-cli", strings.Join(args, " "))
			t.Logf("Output: %s", output)
			t.Fatalf("jelly-cli validate failed for frame %d: %v", frameIdx, err)
		}
	}
}
