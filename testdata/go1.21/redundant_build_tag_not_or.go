//go:build !go1.20 || linux

// MATCH:1 /The build tag "//go:build !go1.20 || linux" is partly redundant for Go 1.21 and can be reduced to "//go:build linux"/

package fixtures
