package jelly

import "errors"

var ErrFeatureNotSupportedRdfStar = errors.New("unsupported feature (rdf_star)")
var ErrFeatureNotSupportedGeneralizedStatements = errors.New("unsupported feature (generalized_statements)")

var ErrDatatypeLookupTableUnavailable = errors.New("datatype lookup table unavailable")

// user may return these from StreamFrameListener to control flow; never returned to user as an error
var ErrSkipFrame = errors.New("skip frame")
var ErrSkipAll = errors.New("skip all")
