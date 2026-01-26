package jelly

import "errors"

var ErrFeatureNotSupportedRdfStar = errors.New("unsupported feature (rdf_star)")
var ErrFeatureNotSupportedGeneralizedStatements = errors.New("unsupported feature (generalized_statements)")

var ErrDatatypeLookupTableUnavailable = errors.New("datatype lookup table unavailable")
