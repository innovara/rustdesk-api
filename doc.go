// Package rustdeskapi is the module root of rustdesk-api. The server's entry
// point is cmd/apimain.go.
//
// This file keeps a buildable package in the repository root: the go:generate
// stubs next to it are excluded from builds (//go:build ignore), and swag
// needs `go list` to succeed here to resolve the module's import paths.
package rustdeskapi
