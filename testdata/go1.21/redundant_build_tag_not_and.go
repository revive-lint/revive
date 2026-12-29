//go:build linux && !go1.20

// MATCH:1 /The build tag "//go:build linux && !go1.20" is never satisfied for Go 1.21, so the file is never built/

package fixtures
