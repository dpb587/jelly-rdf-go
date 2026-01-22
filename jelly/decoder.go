package jelly

import (
	"errors"
	"fmt"
	"io"

	"github.com/dpb587/jelly-rdf-go/jelly/jellycontent"
	"github.com/dpb587/jelly-rdf-go/jellypb"
	"github.com/dpb587/jelly-rdf-go/jellypb/jellypbio"
	"github.com/dpb587/rdfkit-go/encoding"
	"github.com/dpb587/rdfkit-go/ontology/rdf/rdfiri"
	"github.com/dpb587/rdfkit-go/ontology/xsd/xsdiri"
	"github.com/dpb587/rdfkit-go/rdf"
	"github.com/dpb587/rdfkit-go/rdf/blanknodes"
	"google.golang.org/protobuf/proto"
)

type DecoderOption interface {
	apply(s *DecoderConfig)
	newDecoder(streamDecoder jellypbio.RdfStreamReader) (*Decoder, error)
}

type Decoder struct {
	reader          jellypbio.RdfStreamReader
	bnStringFactory blanknodes.StringFactory

	currentQuad rdf.Quad
	err         error

	maxNameTableSize     uint32
	maxPrefixTableSize   uint32
	maxDatatypeTableSize uint32

	options      *jellypb.RdfStreamOptions
	optionsKnown bool

	currentFrame    *jellypb.RdfStreamFrame
	currentFrameIdx int
	currentRowIdx   int

	prefixLookup   []string
	nameLookup     []string
	datatypeLookup []string

	lastPrefixIdInIri uint32
	lastNameIdInIri   uint32

	lastPrefixIdInEntry   uint32
	lastNameIdInEntry     uint32
	lastDatatypeIdInEntry uint32

	// repeats
	lastSubject   rdf.SubjectValue
	lastPredicate rdf.PredicateValue
	lastObject    rdf.ObjectValue

	// physicalType=GRAPHS
	currentGraphKnown bool
}

var _ encoding.QuadsDecoder = &Decoder{}

func NewDecoder(streamDecoder jellypbio.RdfStreamReader, opts ...DecoderOption) (*Decoder, error) {
	compiledOpts := DecoderConfig{}

	for _, opt := range opts {
		opt.apply(&compiledOpts)
	}

	return compiledOpts.newDecoder(streamDecoder)
}

func (*Decoder) GetContentTypeIdentifier() encoding.ContentTypeIdentifier {
	return jellycontent.TypeIdentifier
}

func (d *Decoder) Close() error {
	return nil
}

func (d *Decoder) Err() error {
	if d.err == ErrSkipAll {
		return nil
	}

	return d.err
}

func (d *Decoder) Next() bool {
	if d.err != nil {
		return false
	}

	for {
		if d.currentFrame != nil && d.currentRowIdx < len(d.currentFrame.Rows) {
			row := d.currentFrame.Rows[d.currentRowIdx]
			d.currentRowIdx++

			statement, err := d.processRow(row)
			if err != nil {
				d.err = err

				return false
			} else if statement {
				return true
			}

			continue
		}

		d.currentFrameIdx++

		frame, err := d.reader.ReadFrame()
		if err != nil {
			if errors.Is(err, io.EOF) {
				d.err = nil

				return false
			}

			d.err = err

			return false
		}

		d.currentFrame = frame
		d.currentRowIdx = 0
	}
}

func (d *Decoder) Statement() rdf.Statement {
	return d.Quad()
}

func (d *Decoder) Quad() rdf.Quad {
	return d.currentQuad
}

func (d *Decoder) processRow(row *jellypb.RdfStreamRow) (bool, error) {
	switch r := row.Row.(type) {
	case *jellypb.RdfStreamRow_Options:
		err := d.processOptions(r.Options)
		if err != nil {
			return false, fmt.Errorf("options: %v", err)
		}

		return false, nil
	case *jellypb.RdfStreamRow_Triple:
		if d.optionsKnown && d.options.PhysicalType == jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS {
			return false, fmt.Errorf("invalid row (%s): triple", d.options.PhysicalType)
		}

		err := d.processTriple(r.Triple)
		if err != nil {
			return false, fmt.Errorf("triple: %v", err)
		}

		return true, nil
	case *jellypb.RdfStreamRow_Name:
		err := d.processNameEntry(r.Name)
		if err != nil {
			return false, fmt.Errorf("name_entry: %v", err)
		}

		return false, nil
	case *jellypb.RdfStreamRow_Prefix:
		err := d.processPrefixEntry(r.Prefix)
		if err != nil {
			return false, fmt.Errorf("prefix_entry: %v", err)
		}

		return false, nil
	case *jellypb.RdfStreamRow_Datatype:
		err := d.processDatatypeEntry(r.Datatype)
		if err != nil {
			return false, fmt.Errorf("datatype_entry: %v", err)
		}

		return false, nil
	case *jellypb.RdfStreamRow_Namespace:
		// TODO event hook
		return false, nil
	case *jellypb.RdfStreamRow_Quad:
		if d.optionsKnown && d.options.PhysicalType != jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS {
			return false, fmt.Errorf("invalid row (%s): quad", d.options.PhysicalType)
		}

		err := d.processQuad(r.Quad)
		if err != nil {
			return false, fmt.Errorf("quad: %v", err)
		}

		return true, nil
	case *jellypb.RdfStreamRow_GraphStart:
		if d.optionsKnown && d.options.PhysicalType == jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS {
			return false, fmt.Errorf("invalid row (%s): graph_start", d.options.PhysicalType)
		}

		err := d.processGraphStart(r.GraphStart)
		if err != nil {
			return false, fmt.Errorf("graph_start: %v", err)
		}

		return false, nil
	case *jellypb.RdfStreamRow_GraphEnd:
		if d.optionsKnown && d.options.PhysicalType == jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS {
			return false, fmt.Errorf("invalid row (%s): graph_end", d.options.PhysicalType)
		}

		err := d.processGraphEnd()
		if err != nil {
			return false, fmt.Errorf("graph_end: %v", err)
		}

		return false, nil
	}

	return false, fmt.Errorf("unknown row type: %T", row.Row)
}

func (d *Decoder) processOptions(opts *jellypb.RdfStreamOptions) error {
	if d.optionsKnown {
		if !proto.Equal(d.options, opts) {
			return errors.New("options have changed")
		}

		return nil
	}

	switch opts.Version {
	case 1, 2:
		// good
	default:
		return fmt.Errorf("version: unsupported value: %v", opts.Version)
	}

	switch opts.PhysicalType {
	case jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_TRIPLES,
		jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_GRAPHS,
		jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_QUADS:
		// good
	default:
		return fmt.Errorf("physical_type: unknown value: %v", opts.PhysicalType)
	}

	if opts.MaxNameTableSize < 8 {
		return fmt.Errorf("max_name_table_size: invalid value (protocol min: 8): %v", opts.MaxNameTableSize)
	} else if opts.MaxNameTableSize > d.maxNameTableSize {
		return fmt.Errorf("max_name_table_size: invalid value (system max: %d): %v", d.maxNameTableSize, opts.MaxNameTableSize)
	}

	d.nameLookup = make([]string, opts.MaxNameTableSize)

	if opts.MaxPrefixTableSize > 0 {
		if opts.MaxPrefixTableSize > d.maxPrefixTableSize {
			return fmt.Errorf("max_prefix_table_size: invalid value (system max: %d): %v", d.maxPrefixTableSize, opts.MaxPrefixTableSize)
		}

		d.prefixLookup = make([]string, opts.MaxPrefixTableSize)
	}

	if opts.MaxDatatypeTableSize > 0 {
		if opts.MaxDatatypeTableSize > d.maxDatatypeTableSize {
			return fmt.Errorf("max_datatype_table_size: invalid value (system max: %d): %v", d.maxDatatypeTableSize, opts.MaxDatatypeTableSize)
		}

		d.datatypeLookup = make([]string, opts.MaxDatatypeTableSize)
	}

	d.options = opts
	d.optionsKnown = true

	return nil
}

func (d *Decoder) processTriple(triple *jellypb.RdfTriple) error {
	if !d.optionsKnown {
		return fmt.Errorf("received triple before stream options")
	} else if d.options.PhysicalType == jellypb.PhysicalStreamType_PHYSICAL_STREAM_TYPE_GRAPHS && !d.currentGraphKnown {
		return fmt.Errorf("triple outside of graph in GRAPHS stream")
	}

	switch s := triple.Subject.(type) {
	case *jellypb.RdfTriple_SIri:
		iri, err := d.processIri(s.SIri)
		if err != nil {
			return fmt.Errorf("subject: iri: %w", err)
		}

		d.lastSubject = iri
		d.currentQuad.Triple.Subject = d.lastSubject
	case *jellypb.RdfTriple_SBnode:
		d.lastSubject = d.bnStringFactory.NewStringBlankNode(s.SBnode)
		d.currentQuad.Triple.Subject = d.lastSubject
	case *jellypb.RdfTriple_SLiteral:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("subject: invalid term type[=literal]: options.generalized_statements=false")
		}

		return fmt.Errorf("subject: invalid term type[=literal]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfTriple_STripleTerm:
		if !d.options.RdfStar {
			return fmt.Errorf("subject: invalid term type[=triple]: options.rdf_star=false")
		}

		return fmt.Errorf("subject: invalid term type[=triple]: %w", ErrFeatureNotSupportedRdfStar)
	case nil:
		if d.lastSubject == nil {
			return fmt.Errorf("subject: invalid value: repeated without previous")
		}

		d.currentQuad.Triple.Subject = d.lastSubject
	default:
		return fmt.Errorf("subject: unknown type: %T", s)
	}

	switch p := triple.Predicate.(type) {
	case *jellypb.RdfTriple_PIri:
		iri, err := d.processIri(p.PIri)
		if err != nil {
			return fmt.Errorf("predicate: iri: %w", err)
		}

		d.lastPredicate = iri
		d.currentQuad.Triple.Predicate = d.lastPredicate
	case *jellypb.RdfTriple_PBnode:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("predicate: invalid term type[=bnode]: options.generalized_statements=false")
		}

		return fmt.Errorf("predicate: invalid term type[=bnode]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfTriple_PLiteral:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("predicate: invalid term type[=literal]: options.generalized_statements=false")
		}

		return fmt.Errorf("predicate: invalid term type[=literal]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfTriple_PTripleTerm:
		if !d.options.RdfStar {
			return fmt.Errorf("predicate: invalid term type[=triple]: options.rdf_star=false")
		}

		return fmt.Errorf("predicate: invalid term type[=triple]: %w", ErrFeatureNotSupportedRdfStar)
	case nil:
		if d.lastPredicate == nil {
			return fmt.Errorf("predicate: invalid value: repeated without previous")
		}

		d.currentQuad.Triple.Predicate = d.lastPredicate
	default:
		return fmt.Errorf("predicate: unknown type: %T", p)
	}

	switch o := triple.Object.(type) {
	case *jellypb.RdfTriple_OIri:
		iri, err := d.processIri(o.OIri)
		if err != nil {
			return fmt.Errorf("object: iri: %w", err)
		}

		d.lastObject = iri
		d.currentQuad.Triple.Object = d.lastObject
	case *jellypb.RdfTriple_OBnode:
		d.lastObject = d.bnStringFactory.NewStringBlankNode(o.OBnode)
		d.currentQuad.Triple.Object = d.lastObject
	case *jellypb.RdfTriple_OLiteral:
		literal, err := d.processLiteral(o.OLiteral)
		if err != nil {
			return fmt.Errorf("object: literal: %w", err)
		}

		d.lastObject = literal
		d.currentQuad.Triple.Object = d.lastObject
	case *jellypb.RdfTriple_OTripleTerm:
		if !d.options.RdfStar {
			return fmt.Errorf("object: invalid term type[=triple]: options.rdf_star=false")
		}

		return fmt.Errorf("object: invalid term type[=triple]: %w", ErrFeatureNotSupportedRdfStar)
	case nil:
		if d.lastObject == nil {
			return fmt.Errorf("object: invalid value: repeated without previous")
		}

		d.currentQuad.Triple.Object = d.lastObject
	default:
		return fmt.Errorf("object: unknown type: %T", o)
	}

	return nil
}

func (d *Decoder) processQuad(quad *jellypb.RdfQuad) error {
	if !d.optionsKnown {
		return fmt.Errorf("received quad before stream options")
	}

	switch s := quad.Subject.(type) {
	case *jellypb.RdfQuad_SIri:
		iri, err := d.processIri(s.SIri)
		if err != nil {
			return fmt.Errorf("subject: iri: %w", err)
		}

		d.lastSubject = iri
		d.currentQuad.Triple.Subject = d.lastSubject
	case *jellypb.RdfQuad_SBnode:
		d.lastSubject = d.bnStringFactory.NewStringBlankNode(s.SBnode)
		d.currentQuad.Triple.Subject = d.lastSubject
	case *jellypb.RdfQuad_SLiteral:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("subject: invalid term type[=literal]: options.generalized_statements=false")
		}

		return fmt.Errorf("subject: invalid term type[=literal]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfQuad_STripleTerm:
		if !d.options.RdfStar {
			return fmt.Errorf("subject: invalid term type[=triple]: options.rdf_star=false")
		}

		return fmt.Errorf("subject: invalid term type[=triple]: %w", ErrFeatureNotSupportedRdfStar)
	case nil:
		if d.lastSubject == nil {
			return fmt.Errorf("subject: invalid value: repeated without previous")
		}

		d.currentQuad.Triple.Subject = d.lastSubject
	default:
		return fmt.Errorf("subject: unknown type: %T", s)
	}

	switch p := quad.Predicate.(type) {
	case *jellypb.RdfQuad_PIri:
		iri, err := d.processIri(p.PIri)
		if err != nil {
			return fmt.Errorf("predicate: iri: %w", err)
		}

		d.lastPredicate = iri
		d.currentQuad.Triple.Predicate = d.lastPredicate
	case *jellypb.RdfQuad_PBnode:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("predicate: invalid term type[=bnode]: options.generalized_statements=false")
		}

		return fmt.Errorf("predicate: invalid term type[=bnode]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfQuad_PLiteral:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("predicate: invalid term type[=literal]: options.generalized_statements=false")
		}

		return fmt.Errorf("predicate: invalid term type[=literal]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfQuad_PTripleTerm:
		if !d.options.RdfStar {
			return fmt.Errorf("predicate: invalid term type[=triple]: options.rdf_star=false")
		}

		return fmt.Errorf("predicate: invalid term type[=triple]: %w", ErrFeatureNotSupportedRdfStar)
	case nil:
		if d.lastPredicate == nil {
			return fmt.Errorf("predicate: invalid value: repeated without previous")
		}

		d.currentQuad.Triple.Predicate = d.lastPredicate
	default:
		return fmt.Errorf("predicate: unknown type: %T", p)
	}

	switch o := quad.Object.(type) {
	case *jellypb.RdfQuad_OIri:
		iri, err := d.processIri(o.OIri)
		if err != nil {
			return fmt.Errorf("object: iri: %w", err)
		}

		d.lastObject = iri
		d.currentQuad.Triple.Object = d.lastObject
	case *jellypb.RdfQuad_OBnode:
		d.lastObject = d.bnStringFactory.NewStringBlankNode(o.OBnode)
		d.currentQuad.Triple.Object = d.lastObject
	case *jellypb.RdfQuad_OLiteral:
		literal, err := d.processLiteral(o.OLiteral)
		if err != nil {
			return fmt.Errorf("object: literal: %w", err)
		}

		d.lastObject = literal
		d.currentQuad.Triple.Object = d.lastObject
	case *jellypb.RdfQuad_OTripleTerm:
		if !d.options.RdfStar {
			return fmt.Errorf("object: invalid term type[=triple]: options.rdf_star=false")
		}

		return fmt.Errorf("object: invalid term type[=triple]: %w", ErrFeatureNotSupportedRdfStar)
	case nil:
		if d.lastObject == nil {
			return fmt.Errorf("object: invalid value: repeated without previous")
		}

		d.currentQuad.Triple.Object = d.lastObject
	default:
		return fmt.Errorf("object: unknown type: %T", o)
	}

	switch g := quad.Graph.(type) {
	case *jellypb.RdfQuad_GIri:
		iri, err := d.processIri(g.GIri)
		if err != nil {
			return fmt.Errorf("graph: iri: %w", err)
		}

		d.currentQuad.GraphName = iri
	case *jellypb.RdfQuad_GBnode:
		d.currentQuad.GraphName = d.bnStringFactory.NewStringBlankNode(g.GBnode)
	case *jellypb.RdfQuad_GLiteral:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("graph: invalid term type[=literal]: options.generalized_statements=false")
		}

		return fmt.Errorf("graph: invalid term type[=literal]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfQuad_GDefaultGraph:
		d.currentQuad.GraphName = nil
	case nil:
		// repeated
	default:
		return fmt.Errorf("graph: unknown type: %T", g)
	}

	return nil
}

func (d *Decoder) processIri(iri *jellypb.RdfIri) (rdf.IRI, error) {
	prefixId := iri.PrefixId

	if prefixId == 0 {
		prefixId = d.lastPrefixIdInIri
	} else {
		d.lastPrefixIdInIri = prefixId
	}

	nameId := iri.NameId
	if nameId == 0 {
		nameId = d.lastNameIdInIri + 1
	}

	d.lastNameIdInIri = nameId

	var prefix string

	if prefixId > 0 {
		if d.prefixLookup == nil || int(prefixId) > len(d.prefixLookup) {
			return "", fmt.Errorf("prefix_id %d out of range", prefixId)
		}

		prefix = d.prefixLookup[prefixId-1]
	}

	if int(nameId) > len(d.nameLookup) {
		return "", fmt.Errorf("name_id %d out of range (1-%d)", nameId, len(d.nameLookup))
	}

	return rdf.IRI(prefix + d.nameLookup[nameId-1]), nil
}

func (d *Decoder) processLiteral(lit *jellypb.RdfLiteral) (rdf.Literal, error) {
	switch kind := lit.LiteralKind.(type) {
	case *jellypb.RdfLiteral_Langtag:
		return rdf.Literal{
			LexicalForm: lit.Lex,
			Datatype:    rdfiri.LangString_Datatype,
			Tag: rdf.LanguageLiteralTag{
				Language: kind.Langtag,
			},
		}, nil
	case *jellypb.RdfLiteral_Datatype:
		if d.datatypeLookup == nil {
			return rdf.Literal{}, fmt.Errorf("datatype lookup table not enabled")
		}

		datatypeId := kind.Datatype
		if datatypeId < 1 { // 0 not allowed
			return rdf.Literal{}, fmt.Errorf("invalid datatype_id: %d", datatypeId)
		} else if int(datatypeId) > len(d.datatypeLookup) {
			return rdf.Literal{}, fmt.Errorf("datatype_id %d out of range", datatypeId)
		}

		return rdf.Literal{
			LexicalForm: lit.Lex,
			Datatype:    rdf.IRI(d.datatypeLookup[datatypeId-1]),
		}, nil
	case nil:
		return rdf.Literal{
			LexicalForm: lit.Lex,
			Datatype:    xsdiri.String_Datatype,
		}, nil
	default:
		return rdf.Literal{}, fmt.Errorf("unknown literal kind: %T", kind)
	}
}

func (d *Decoder) processNameEntry(entry *jellypb.RdfNameEntry) error {
	id := entry.Id
	if id == 0 {
		id = d.lastNameIdInEntry + 1
	}

	if int(id) > len(d.nameLookup) {
		return fmt.Errorf("name entry id %d out of range (1-%d)", id, len(d.nameLookup))
	}

	d.nameLookup[id-1] = entry.Value
	d.lastNameIdInEntry = id

	return nil
}

func (d *Decoder) processPrefixEntry(entry *jellypb.RdfPrefixEntry) error {
	if d.prefixLookup == nil {
		return fmt.Errorf("prefix lookup table not enabled")
	}

	id := entry.Id
	if id == 0 {
		id = d.lastPrefixIdInEntry + 1
	}

	if int(id) > len(d.prefixLookup) {
		return fmt.Errorf("prefix entry id %d out of range (1-%d)", id, len(d.prefixLookup))
	}

	d.prefixLookup[id-1] = entry.Value
	d.lastPrefixIdInEntry = id

	return nil
}

func (d *Decoder) processDatatypeEntry(entry *jellypb.RdfDatatypeEntry) error {
	if d.datatypeLookup == nil {
		return fmt.Errorf("datatype lookup table not enabled")
	}

	id := entry.Id
	if id == 0 {
		id = d.lastDatatypeIdInEntry + 1
	}

	if int(id) > len(d.datatypeLookup) {
		return fmt.Errorf("datatype entry id %d out of range (1-%d)", id, len(d.datatypeLookup))
	}

	d.datatypeLookup[id-1] = entry.Value
	d.lastDatatypeIdInEntry = id

	return nil
}

func (d *Decoder) processGraphStart(graphStart *jellypb.RdfGraphStart) error {
	if !d.optionsKnown {
		return fmt.Errorf("received graph_start before stream options")
	} else if d.currentGraphKnown {
		return fmt.Errorf("graph_start encountered inside another graph")
	}

	switch g := graphStart.Graph.(type) {
	case *jellypb.RdfGraphStart_GIri:
		iri, err := d.processIri(g.GIri)
		if err != nil {
			return fmt.Errorf("invalid graph IRI: %w", err)
		}

		d.currentQuad.GraphName = iri
	case *jellypb.RdfGraphStart_GBnode:
		d.currentQuad.GraphName = d.bnStringFactory.NewStringBlankNode(g.GBnode)
	case *jellypb.RdfGraphStart_GLiteral:
		if !d.options.GeneralizedStatements {
			return fmt.Errorf("subject: invalid term type[=literal]: options.generalized_statements=false")
		}

		return fmt.Errorf("subject: invalid term type[=literal]: %w", ErrFeatureNotSupportedGeneralizedStatements)
	case *jellypb.RdfGraphStart_GDefaultGraph:
		d.currentQuad.GraphName = nil
	case nil:
		return fmt.Errorf("graph_start must specify a graph node")
	default:
		return fmt.Errorf("unknown graph node type: %T", g)
	}

	d.currentGraphKnown = true

	return nil
}

func (d *Decoder) processGraphEnd() error {
	if !d.currentGraphKnown {
		return fmt.Errorf("graph_end encountered outside a graph")
	}

	d.currentQuad.GraphName = nil
	d.currentGraphKnown = false

	return nil
}
