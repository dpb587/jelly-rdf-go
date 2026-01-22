package jelly

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/encoding"
	"github.com/dpb587/rdfkit-go/ontology/rdf/rdfiri"
	"github.com/dpb587/rdfkit-go/ontology/xsd/xsdiri"
	"github.com/dpb587/rdfkit-go/rdf"
	"github.com/dpb587/rdfkit-go/rdf/blanknodes"
	orderedmap "github.com/wk8/go-ordered-map/v2"
)

type EncoderOption interface {
	apply(s *EncoderConfig)
	newEncoder(streamEncoder jellypbio.RdfStreamWriter) (*Encoder, error)
}

type Encoder struct {
	streamEncoder jellypbio.RdfStreamWriter

	bnStringProvider blanknodes.StringProvider
	options          *jellypb.RdfStreamOptions
	writeOptions     EncoderConfig_WriteStreamOptions
	maxRowsPerFrame  int

	nameLookup     *orderedmap.OrderedMap[string, uint32]
	prefixLookup   *orderedmap.OrderedMap[string, uint32]
	datatypeLookup *orderedmap.OrderedMap[string, uint32]

	lastPrefixIdInIri uint32
	lastNameIdInIri   uint32

	lastPrefixIdInEntry   uint32
	lastNameIdInEntry     uint32
	lastDatatypeIdInEntry uint32

	lastSubject    rdf.SubjectValue
	lastPredicate  rdf.PredicateValue
	lastObject     rdf.ObjectValue
	lastGraph      rdf.GraphNameValue
	lastGraphKnown bool // since lastGraph == rdf.DefaultGraph == nil

	currentFrame    *jellypb.RdfStreamFrame
	currentFrameIdx int

	err error
}

var _ encoding.QuadsEncoder = &Encoder{}

func NewEncoder(streamEncoder jellypbio.RdfStreamWriter, opts ...EncoderOption) (*Encoder, error) {
	compiledOpts := EncoderConfig{}

	for _, opt := range opts {
		opt.apply(&compiledOpts)
	}

	return compiledOpts.newEncoder(streamEncoder)
}

func (*Encoder) GetContentTypeIdentifier() encoding.ContentTypeIdentifier {
	return jellycontent.TypeIdentifier
}

func (e *Encoder) GetContentMetadata() encoding.ContentMetadata {
	return jellycontent.DefaultContentMetadata
}

func (e *Encoder) AddQuad(ctx context.Context, quad rdf.Quad) error {
	if e.err != nil {
		return e.err
	}

	if e.maxRowsPerFrame > 0 && len(e.currentFrame.Rows) >= e.maxRowsPerFrame {
		if err := e.FlushFrame(); err != nil {
			e.err = err

			return err
		}
	}

	switch e.options.PhysicalType {
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS:
		return e.encodeQuadRow(quad)
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_TRIPLES:
		if quad.GraphName != nil {
			return fmt.Errorf("cannot encode named graph quad in TRIPLES stream")
		}

		return e.encodeTripleRow(quad.Triple)
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_GRAPHS:
		return e.encodeQuadAsGraph(quad)
	default:
		return fmt.Errorf("unsupported physical stream type: %v", e.options.PhysicalType)
	}
}

func (e *Encoder) Close() error {
	if e.options.PhysicalType == jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_GRAPHS && e.lastGraphKnown {
		e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
			Row: &jellypb.RdfStreamRow_GraphEnd{},
		})
	}

	if len(e.currentFrame.Rows) > 0 {
		if err := e.FlushFrame(); err != nil {
			return err
		}
	}

	e.err = io.ErrClosedPipe

	return nil
}

func (e *Encoder) FlushFrame() error {
	if len(e.currentFrame.Rows) == 0 {
		return nil
	}

	err := e.streamEncoder.WriteFrame(e.currentFrame)
	if err != nil {
		return fmt.Errorf("write frame: %w", err)
	}

	e.openNewFrame()

	return nil
}

func (e *Encoder) openNewFrame() {
	e.currentFrame = &jellypb.RdfStreamFrame{}
	e.currentFrameIdx++

	if e.currentFrameIdx == 0 && e.writeOptions == EncoderConfig_WriteStreamOptions_FIRST_FRAME {
		e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
			Row: &jellypb.RdfStreamRow_Options{
				Options: e.options,
			},
		})
	}
}

func (e *Encoder) encodeTripleRow(triple rdf.Triple) error {
	pbTriple := &jellypb.RdfTriple{}

	if e.lastSubject == nil || !triple.Subject.TermEquals(e.lastSubject) {
		e.lastSubject = triple.Subject

		switch s := triple.Subject.(type) {
		case rdf.BlankNode:
			pbTriple.Subject = &jellypb.RdfTriple_SBnode{
				SBnode: e.bnStringProvider.GetBlankNodeString(s),
			}
		case rdf.IRI:
			pbTriple.Subject = &jellypb.RdfTriple_SIri{
				SIri: e.encodeIRI(s),
			}
		default:
			return fmt.Errorf("subject: unsupported subject type: %T", s)
		}
	}

	if e.lastPredicate == nil || !triple.Predicate.TermEquals(e.lastPredicate) {
		e.lastPredicate = triple.Predicate

		switch p := triple.Predicate.(type) {
		case rdf.IRI:
			pbTriple.Predicate = &jellypb.RdfTriple_PIri{
				PIri: e.encodeIRI(p),
			}
		default:
			return fmt.Errorf("predicate: unsupported predicate type: %T", p)
		}
	}

	if e.lastObject == nil || !triple.Object.TermEquals(e.lastObject) {
		e.lastObject = triple.Object

		switch o := triple.Object.(type) {
		case rdf.BlankNode:
			pbTriple.Object = &jellypb.RdfTriple_OBnode{
				OBnode: e.bnStringProvider.GetBlankNodeString(o),
			}
		case rdf.IRI:
			pbTriple.Object = &jellypb.RdfTriple_OIri{
				OIri: e.encodeIRI(o),
			}
		case rdf.Literal:
			lit, err := e.encodeLiteral(o)
			if err != nil {
				return fmt.Errorf("object: %w", err)
			}

			pbTriple.Object = &jellypb.RdfTriple_OLiteral{
				OLiteral: lit,
			}
		default:
			return fmt.Errorf("object: unsupported object type: %T", o)
		}
	}

	e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
		Row: &jellypb.RdfStreamRow_Triple{
			Triple: pbTriple,
		},
	})

	return nil
}

func (e *Encoder) encodeQuadRow(quad rdf.Quad) error {
	pbQuad := &jellypb.RdfQuad{}

	if e.lastSubject == nil || !quad.Triple.Subject.TermEquals(e.lastSubject) {
		e.lastSubject = quad.Triple.Subject

		switch s := quad.Triple.Subject.(type) {
		case rdf.BlankNode:
			pbQuad.Subject = &jellypb.RdfQuad_SBnode{
				SBnode: e.bnStringProvider.GetBlankNodeString(s),
			}
		case rdf.IRI:
			pbQuad.Subject = &jellypb.RdfQuad_SIri{
				SIri: e.encodeIRI(s),
			}
		default:
			return fmt.Errorf("subject: unsupported subject type: %T", s)
		}
	}

	if e.lastPredicate == nil || !quad.Triple.Predicate.TermEquals(e.lastPredicate) {
		e.lastPredicate = quad.Triple.Predicate

		switch p := quad.Triple.Predicate.(type) {
		case rdf.IRI:
			pbQuad.Predicate = &jellypb.RdfQuad_PIri{
				PIri: e.encodeIRI(p),
			}
		default:
			return fmt.Errorf("predicate: unsupported predicate type: %T", p)
		}
	}

	if e.lastObject == nil || !quad.Triple.Object.TermEquals(e.lastObject) {
		e.lastObject = quad.Triple.Object

		switch o := quad.Triple.Object.(type) {
		case rdf.BlankNode:
			pbQuad.Object = &jellypb.RdfQuad_OBnode{
				OBnode: e.bnStringProvider.GetBlankNodeString(o),
			}
		case rdf.IRI:
			pbQuad.Object = &jellypb.RdfQuad_OIri{
				OIri: e.encodeIRI(o),
			}
		case rdf.Literal:
			lit, err := e.encodeLiteral(o)
			if err != nil {
				return fmt.Errorf("object: %w", err)
			}

			pbQuad.Object = &jellypb.RdfQuad_OLiteral{
				OLiteral: lit,
			}
		default:
			return fmt.Errorf("object: unsupported object type: %T", o)
		}
	}

	shouldEncodeGraph := !e.lastGraphKnown

	if e.lastGraphKnown {
		if e.lastGraph == nil && quad.GraphName != nil {
			shouldEncodeGraph = true
		} else if e.lastGraph != nil && quad.GraphName == nil {
			shouldEncodeGraph = true
		} else if e.lastGraph != nil && quad.GraphName != nil {
			if lastTerm, ok := e.lastGraph.(rdf.Term); ok {
				if graphTerm, ok := quad.GraphName.(rdf.Term); ok {
					shouldEncodeGraph = !graphTerm.TermEquals(lastTerm)
				}
			}
		}
	}

	if shouldEncodeGraph {
		e.lastGraph = quad.GraphName
		e.lastGraphKnown = true

		if quad.GraphName == nil {
			pbQuad.Graph = &jellypb.RdfQuad_GDefaultGraph{
				GDefaultGraph: &jellypb.RdfDefaultGraph{},
			}
		} else {
			switch g := quad.GraphName.(type) {
			case rdf.BlankNode:
				pbQuad.Graph = &jellypb.RdfQuad_GBnode{
					GBnode: e.bnStringProvider.GetBlankNodeString(g),
				}
			case rdf.IRI:
				pbQuad.Graph = &jellypb.RdfQuad_GIri{
					GIri: e.encodeIRI(g),
				}
			default:
				return fmt.Errorf("graph: unsupported graph type: %T", g)
			}
		}
	}

	e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
		Row: &jellypb.RdfStreamRow_Quad{
			Quad: pbQuad,
		},
	})

	return nil
}

func (e *Encoder) encodeQuadAsGraph(quad rdf.Quad) error {
	needsGraphChange := !e.lastGraphKnown

	if e.lastGraphKnown {
		if e.lastGraph == nil && quad.GraphName != nil {
			needsGraphChange = true
		} else if e.lastGraph != nil && quad.GraphName == nil {
			needsGraphChange = true
		} else if e.lastGraph != nil && quad.GraphName != nil {
			if !quad.GraphName.TermEquals(e.lastGraph) {
				needsGraphChange = true
			}
		}
	}

	if needsGraphChange {
		if e.lastGraphKnown {
			e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
				Row: &jellypb.RdfStreamRow_GraphEnd{},
			})
		}

		pbGraphStart := &jellypb.RdfGraphStart{}

		if quad.GraphName == nil {
			pbGraphStart.Graph = &jellypb.RdfGraphStart_GDefaultGraph{
				GDefaultGraph: &jellypb.RdfDefaultGraph{},
			}
		} else {
			switch g := quad.GraphName.(type) {
			case rdf.BlankNode:
				pbGraphStart.Graph = &jellypb.RdfGraphStart_GBnode{
					GBnode: e.bnStringProvider.GetBlankNodeString(g),
				}
			case rdf.IRI:
				pbGraphStart.Graph = &jellypb.RdfGraphStart_GIri{
					GIri: e.encodeIRI(g),
				}
			default:
				return fmt.Errorf("encode graph start: unsupported graph type: %T", g)
			}
		}

		e.lastGraph = quad.GraphName
		e.lastGraphKnown = true
		e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
			Row: &jellypb.RdfStreamRow_GraphStart{
				GraphStart: pbGraphStart,
			},
		})
	}

	err := e.encodeTripleRow(quad.Triple)
	if err != nil {
		return fmt.Errorf("triple: %w", err)
	}

	return nil
}

func (e *Encoder) encodeIRI(iri rdf.IRI) *jellypb.RdfIri {
	iriStr := string(iri)

	pbIri := &jellypb.RdfIri{}

	if e.options.MaxPrefixTableSize > 0 {
		if lastSep := strings.LastIndexAny(iriStr, "/#"); lastSep > 0 {
			prefixId, _ := e.getOrAddPrefixEntry(iriStr[:lastSep+1])
			iriStr = iriStr[lastSep+1:]

			if prefixId == e.lastPrefixIdInIri {
				pbIri.PrefixId = 0
			} else {
				pbIri.PrefixId = prefixId
			}

			e.lastPrefixIdInIri = prefixId
		}
	}

	nameId := e.getOrAddNameEntry(iriStr)

	if nameId == e.lastNameIdInIri+1 {
		pbIri.NameId = 0
	} else {
		pbIri.NameId = nameId
	}

	e.lastNameIdInIri = nameId

	return pbIri
}

func (e *Encoder) encodeLiteral(literal rdf.Literal) (*jellypb.RdfLiteral, error) {
	pbLit := &jellypb.RdfLiteral{
		Lex: literal.LexicalForm,
	}

	switch literal.Datatype {
	case xsdiri.String_Datatype:
		return pbLit, nil
	case rdfiri.LangString_Datatype:
		if tag, ok := literal.Tag.(rdf.LanguageLiteralTag); ok {
			pbLit.LiteralKind = &jellypb.RdfLiteral_Langtag{
				Langtag: tag.Language,
			}
		} else {
			// invalid?
			pbLit.LiteralKind = &jellypb.RdfLiteral_Langtag{}
		}

		return pbLit, nil
	}

	if e.options.MaxDatatypeTableSize == 0 {
		return nil, ErrDatatypeLookupTableUnavailable
	}

	pbLit.LiteralKind = &jellypb.RdfLiteral_Datatype{
		Datatype: e.getOrAddDatatypeEntry(string(literal.Datatype)),
	}

	return pbLit, nil
}

func (e *Encoder) getOrAddNameEntry(name string) uint32 {
	if id, err := e.nameLookup.GetAndMoveToBack(name); err == nil {
		return id
	}

	var id uint32

	if l := e.nameLookup.Len(); l < int(e.options.MaxNameTableSize) {
		id = uint32(l + 1)
		e.nameLookup.Set(name, id)
	} else {
		oldest := e.nameLookup.Oldest()
		id = oldest.Value

		e.nameLookup.Delete(oldest.Key)
		e.nameLookup.Set(name, id)
	}

	entry := &jellypb.RdfNameEntry{
		Value: name,
	}

	if id != e.lastNameIdInEntry+1 {
		entry.Id = id
	}

	e.lastNameIdInEntry = id

	e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
		Row: &jellypb.RdfStreamRow_Name{
			Name: entry,
		},
	})

	return id
}

func (e *Encoder) getOrAddPrefixEntry(prefix string) (uint32, bool) {
	if id, err := e.prefixLookup.GetAndMoveToBack(prefix); err == nil {
		return id, true
	}

	var id uint32

	if l := e.prefixLookup.Len(); l < int(e.options.MaxPrefixTableSize) {
		id = uint32(l + 1)
		e.prefixLookup.Set(prefix, id)
	} else {
		oldest := e.prefixLookup.Oldest()
		id = oldest.Value

		e.prefixLookup.Delete(oldest.Key)
		e.prefixLookup.Set(prefix, id)
	}

	entry := &jellypb.RdfPrefixEntry{
		Value: prefix,
	}

	if id != e.lastPrefixIdInEntry+1 {
		entry.Id = id
	}

	e.lastPrefixIdInEntry = id

	e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
		Row: &jellypb.RdfStreamRow_Prefix{
			Prefix: entry,
		},
	})

	return id, true
}

func (e *Encoder) getOrAddDatatypeEntry(datatype string) uint32 {
	if id, err := e.datatypeLookup.GetAndMoveToBack(datatype); err == nil {
		return id
	}

	var id uint32

	if l := e.datatypeLookup.Len(); l < int(e.options.MaxDatatypeTableSize) {
		id = uint32(l + 1)
		e.datatypeLookup.Set(datatype, id)
	} else {
		oldest := e.datatypeLookup.Oldest()
		id = oldest.Value

		e.datatypeLookup.Delete(oldest.Key)
		e.datatypeLookup.Set(datatype, id)
	}

	entry := &jellypb.RdfDatatypeEntry{
		Value: datatype,
	}

	if id != e.lastDatatypeIdInEntry+1 {
		entry.Id = id
	}

	e.lastDatatypeIdInEntry = id

	e.currentFrame.Rows = append(e.currentFrame.Rows, &jellypb.RdfStreamRow{
		Row: &jellypb.RdfStreamRow_Datatype{
			Datatype: entry,
		},
	})

	return id
}

// ExportLookupTables returns a copy of the current lookup tables used by the encoder.
// The returned LookupTables contains ordered maps of names, prefixes, and datatypes
// with their corresponding IDs. Tables that are not enabled (e.g., when MaxPrefixTableSize
// or MaxDatatypeTableSize is 0) will be nil in the returned structure.
func (e *Encoder) ExportLookupTables() LookupTables {
	tables := LookupTables{}

	if e.nameLookup != nil {
		tables.Names = make([]LookupTableEntry, 0, e.nameLookup.Len())

		for pair := e.nameLookup.Oldest(); pair != nil; pair = pair.Next() {
			tables.Names = append(tables.Names, LookupTableEntry{
				ID:     pair.Value,
				String: pair.Key,
			})
		}
	}

	if e.prefixLookup != nil {
		tables.Prefixes = make([]LookupTableEntry, 0, e.prefixLookup.Len())

		for pair := e.prefixLookup.Oldest(); pair != nil; pair = pair.Next() {
			tables.Prefixes = append(tables.Prefixes, LookupTableEntry{
				ID:     pair.Value,
				String: pair.Key,
			})
		}
	}

	if e.datatypeLookup != nil {
		tables.Datatypes = make([]LookupTableEntry, 0, e.datatypeLookup.Len())

		for pair := e.datatypeLookup.Oldest(); pair != nil; pair = pair.Next() {
			tables.Datatypes = append(tables.Datatypes, LookupTableEntry{
				ID:     pair.Value,
				String: pair.Key,
			})
		}
	}

	return tables
}
