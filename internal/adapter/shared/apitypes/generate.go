// Package apitypes holds the wire types and the strict server generated from
// api/openapi.yaml, and the mapping between them and the domain.
package apitypes

//go:generate go tool oapi-codegen -config ../../../../api/oapi-codegen.yaml ../../../../api/openapi.yaml
