// Package apitypes holds the wire types and the strict server generated from
// api/openapi.yaml, and the mapping between them and the domain.
package apitypes

// api/openapi.yaml is itself generated: bundle merges its sources in
// api/openapi/, one file per area, before oapi-codegen reads it.
//go:generate go run ./bundle -src ../../../../api/openapi -out ../../../../api/openapi.yaml
//go:generate go tool oapi-codegen -config ../../../../api/oapi-codegen.yaml ../../../../api/openapi.yaml
