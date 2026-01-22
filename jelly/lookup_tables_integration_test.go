package jelly

import (
	"bytes"
	"context"
	"testing"

	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/rdf"
)

// TestLookupTables_Integration tests the full workflow of:
// 1. Creating an encoder
// 2. Encoding some data
// 3. Extracting lookup tables
// 4. Creating a new encoder with those tables
// 5. Encoding more data (should reuse the tables)
func TestLookupTables_Integration_Encoder(t *testing.T) {
	ctx := context.Background()

	// First encoder
	var buf1 bytes.Buffer
	streamEncoder1 := jellypbio.NewPlainRdfStreamWriter(&buf1)
	encoder1, err := NewEncoder(streamEncoder1)
	if err != nil {
		t.Fatalf("Failed to create encoder1: %v", err)
	}

	// Encode some data
	quad1 := rdf.Quad{
		Triple: rdf.Triple{
			Subject:   rdf.IRI("http://example.com/subject1"),
			Predicate: rdf.IRI("http://example.com/predicate1"),
			Object:    rdf.IRI("http://example.com/object1"),
		},
		GraphName: nil,
	}

	if err := encoder1.AddQuad(ctx, quad1); err != nil {
		t.Fatalf("Failed to add quad1: %v", err)
	}

	// Get the lookup tables
	tables := encoder1.ExportLookupTables()

	// Verify tables are populated
	if len(tables.Names) == 0 {
		t.Fatal("Names table should not be empty")
	}
	if len(tables.Prefixes) == 0 {
		t.Fatal("Prefixes table should not be empty")
	}

	t.Logf("After encoding 1 quad: Names=%d, Prefixes=%d, Datatypes=%d",
		len(tables.Names), len(tables.Prefixes), len(tables.Datatypes))

	// Close first encoder
	if err := encoder1.Close(); err != nil {
		t.Fatalf("Failed to close encoder1: %v", err)
	}

	// Second encoder with initial tables
	var buf2 bytes.Buffer
	streamEncoder2 := jellypbio.NewPlainRdfStreamWriter(&buf2)
	encoder2, err := NewEncoder(
		streamEncoder2,
		EncoderConfig{}.SetInitialLookupTables(tables),
	)
	if err != nil {
		t.Fatalf("Failed to create encoder2: %v", err)
	}

	// Verify second encoder has the tables
	tables2 := encoder2.ExportLookupTables()
	if len(tables2.Names) != len(tables.Names) {
		t.Errorf("Names table size mismatch: expected %d, got %d",
			len(tables.Names), len(tables2.Names))
	}
	if len(tables2.Prefixes) != len(tables.Prefixes) {
		t.Errorf("Prefixes table size mismatch: expected %d, got %d",
			len(tables.Prefixes), len(tables2.Prefixes))
	}

	// Encode another quad using same prefix (should reuse lookup table entries)
	quad2 := rdf.Quad{
		Triple: rdf.Triple{
			Subject:   rdf.IRI("http://example.com/subject2"),   // same prefix
			Predicate: rdf.IRI("http://example.com/predicate2"), // same prefix
			Object:    rdf.IRI("http://example.com/object2"),    // same prefix
		},
		GraphName: nil,
	}

	if err := encoder2.AddQuad(ctx, quad2); err != nil {
		t.Fatalf("Failed to add quad2: %v", err)
	}

	// Get tables again
	tables3 := encoder2.ExportLookupTables()

	// The prefix count should not have increased (reusing "http://example.com/")
	if len(tables3.Prefixes) > len(tables2.Prefixes) {
		t.Errorf("Prefix table grew unexpectedly: from %d to %d",
			len(tables2.Prefixes), len(tables3.Prefixes))
	}

	// The names count should have increased (new names: subject2, predicate2, object2)
	if len(tables3.Names) <= len(tables2.Names) {
		t.Errorf("Names table should have grown: from %d to %d",
			len(tables2.Names), len(tables3.Names))
	}

	t.Logf("After encoding another quad: Names=%d, Prefixes=%d, Datatypes=%d",
		len(tables3.Names), len(tables3.Prefixes), len(tables3.Datatypes))

	if err := encoder2.Close(); err != nil {
		t.Fatalf("Failed to close encoder2: %v", err)
	}
}

// TestLookupTables_Integration_Decoder tests the full workflow of:
// 1. Creating an encoder with lookup tables
// 2. Encoding data
// 3. Extracting lookup tables
// 4. Creating a decoder with those tables
// 5. Decoding data that references the pre-populated tables
func TestLookupTables_Integration_Decoder(t *testing.T) {
	ctx := context.Background()

	// Create initial lookup tables
	initialTables := LookupTables{}
	initialTables.Names = append(initialTables.Names, LookupTableEntry{ID: 1, String: "subject"})
	initialTables.Names = append(initialTables.Names, LookupTableEntry{ID: 2, String: "predicate"})
	initialTables.Names = append(initialTables.Names, LookupTableEntry{ID: 3, String: "object"})
	initialTables.Prefixes = append(initialTables.Prefixes, LookupTableEntry{ID: 1, String: "http://example.com/"})

	// Create encoder with initial tables
	var encBuf bytes.Buffer
	streamEncoder := jellypbio.NewPlainRdfStreamWriter(&encBuf)
	encoder, err := NewEncoder(
		streamEncoder,
		EncoderConfig{}.SetInitialLookupTables(initialTables),
	)
	if err != nil {
		t.Fatalf("Failed to create encoder: %v", err)
	}

	// Encode a quad that will use the pre-populated tables
	quad := rdf.Quad{
		Triple: rdf.Triple{
			Subject:   rdf.IRI("http://example.com/subject"),
			Predicate: rdf.IRI("http://example.com/predicate"),
			Object:    rdf.IRI("http://example.com/object"),
		},
		GraphName: nil,
	}

	if err := encoder.AddQuad(ctx, quad); err != nil {
		t.Fatalf("Failed to add quad: %v", err)
	}

	// Get the lookup tables from encoder
	encoderTables := encoder.ExportLookupTables()

	if err := encoder.Close(); err != nil {
		t.Fatalf("Failed to close encoder: %v", err)
	}

	// Now decode using the same initial tables
	// We need to provide the stream options for the decoder to know the table sizes
	streamDecoder := jellypbio.NewPlainRdfStreamReader(&encBuf)
	decoder, err := NewDecoder(
		streamDecoder,
		DecoderConfig{}.
			SetInitialLookupTables(encoderTables).
			SetInitialStreamOptions(&jellypb.RdfStreamOptions{
				Version:               2,
				PhysicalType:          jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS,
				MaxNameTableSize:      4000,
				MaxPrefixTableSize:    150,
				MaxDatatypeTableSize:  32,
				GeneralizedStatements: false,
				RdfStar:               false,
			}),
	)
	if err != nil {
		t.Fatalf("Failed to create decoder: %v", err)
	}

	// Decode the quad
	if !decoder.Next() {
		t.Fatalf("Expected to decode a quad, got error: %v", decoder.Err())
	}

	decodedQuad := decoder.Quad()

	// Verify decoded quad matches original
	if decodedQuad.Triple.Subject != quad.Triple.Subject {
		t.Errorf("Subject mismatch: expected %v, got %v",
			quad.Triple.Subject, decodedQuad.Triple.Subject)
	}
	if decodedQuad.Triple.Predicate != quad.Triple.Predicate {
		t.Errorf("Predicate mismatch: expected %v, got %v",
			quad.Triple.Predicate, decodedQuad.Triple.Predicate)
	}
	if decodedQuad.Triple.Object != quad.Triple.Object {
		t.Errorf("Object mismatch: expected %v, got %v",
			quad.Triple.Object, decodedQuad.Triple.Object)
	}

	// Should be no more quads
	if decoder.Next() {
		t.Error("Expected no more quads")
	}

	if decoder.Err() != nil {
		t.Errorf("Decoder error: %v", decoder.Err())
	}
}

// TestLookupTables_OrderPreservation verifies that the order of entries
// in lookup tables is preserved through copy operations
func TestLookupTables_OrderPreservation(t *testing.T) {
	ctx := context.Background()

	// Create encoder and add several quads
	var buf bytes.Buffer
	streamEncoder := jellypbio.NewPlainRdfStreamWriter(&buf)
	encoder, err := NewEncoder(streamEncoder)
	if err != nil {
		t.Fatalf("Failed to create encoder: %v", err)
	}

	// Add quads in a specific order
	quads := []rdf.Quad{
		{
			Triple: rdf.Triple{
				Subject:   rdf.IRI("http://a.com/s1"),
				Predicate: rdf.IRI("http://a.com/p1"),
				Object:    rdf.IRI("http://a.com/o1"),
			},
		},
		{
			Triple: rdf.Triple{
				Subject:   rdf.IRI("http://b.com/s2"),
				Predicate: rdf.IRI("http://b.com/p2"),
				Object:    rdf.IRI("http://b.com/o2"),
			},
		},
		{
			Triple: rdf.Triple{
				Subject:   rdf.IRI("http://c.com/s3"),
				Predicate: rdf.IRI("http://c.com/p3"),
				Object:    rdf.IRI("http://c.com/o3"),
			},
		},
	}

	for _, quad := range quads {
		if err := encoder.AddQuad(ctx, quad); err != nil {
			t.Fatalf("Failed to add quad: %v", err)
		}
	}

	// Get lookup tables
	tables := encoder.ExportLookupTables()

	// Verify order is preserved in names
	var namesOrder []string
	for _, entry := range tables.Names {
		namesOrder = append(namesOrder, entry.String)
	}

	if len(namesOrder) == 0 {
		t.Fatal("Names table is empty")
	}

	t.Logf("Names order: %v", namesOrder)

	// Verify order is preserved in prefixes
	var prefixesOrder []string
	for _, entry := range tables.Prefixes {
		prefixesOrder = append(prefixesOrder, entry.String)
	}

	if len(prefixesOrder) == 0 {
		t.Fatal("Prefixes table is empty")
	}

	t.Logf("Prefixes order: %v", prefixesOrder)

	// Create a new encoder with these tables
	var buf2 bytes.Buffer
	streamEncoder2 := jellypbio.NewPlainRdfStreamWriter(&buf2)
	encoder2, err := NewEncoder(
		streamEncoder2,
		EncoderConfig{}.SetInitialLookupTables(tables),
	)
	if err != nil {
		t.Fatalf("Failed to create encoder2: %v", err)
	}

	// Get tables from new encoder
	tables2 := encoder2.ExportLookupTables()

	// Verify order is preserved
	var namesOrder2 []string
	for _, entry := range tables2.Names {
		namesOrder2 = append(namesOrder2, entry.String)
	}

	var prefixesOrder2 []string
	for _, entry := range tables2.Prefixes {
		prefixesOrder2 = append(prefixesOrder2, entry.String)
	}

	// Compare orders
	if len(namesOrder) != len(namesOrder2) {
		t.Errorf("Names order length mismatch: %d vs %d", len(namesOrder), len(namesOrder2))
	} else {
		for i := range namesOrder {
			if namesOrder[i] != namesOrder2[i] {
				t.Errorf("Names order mismatch at index %d: %s vs %s",
					i, namesOrder[i], namesOrder2[i])
			}
		}
	}

	if len(prefixesOrder) != len(prefixesOrder2) {
		t.Errorf("Prefixes order length mismatch: %d vs %d", len(prefixesOrder), len(prefixesOrder2))
	} else {
		for i := range prefixesOrder {
			if prefixesOrder[i] != prefixesOrder2[i] {
				t.Errorf("Prefixes order mismatch at index %d: %s vs %s",
					i, prefixesOrder[i], prefixesOrder2[i])
			}
		}
	}
}
