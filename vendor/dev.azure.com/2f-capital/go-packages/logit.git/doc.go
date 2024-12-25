// Package logit provides a logging interface for Go backend applications.
// It is a wrapper around the uber-go/zap package that has all the functionality
// of zap, plus some additional features.
//
// Supported features:
//
// - extracting and logging values from context.Context
//
// - support for third party loggers (e.g. pgx)
package logit
