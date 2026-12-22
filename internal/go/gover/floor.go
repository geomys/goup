package gover

import (
	"geomys.org/goup/internal/go/base"
	"geomys.org/goup/internal/go/cfg"
)

// DefaultFloor is the local toolchain version goup acts as when GOUPTOOLCHAIN
// is unset. Like the bundled toolchain of a standard Go installation, it runs
// outside a module, in GOPATH mode, with GOTOOLCHAIN=local, and whenever
// go.mod specifies an older version.
//
// Keep this on a release that requires ML-DSA signatures from sum.golang.org
// (Go 1.26.12+ or Go 1.27.5+).
//
// DefaultFloor is a var so tests can override it.
var DefaultFloor = "go1.27.5"

// floor returns the local toolchain version goup acts as: GOUPTOOLCHAIN if set,
// otherwise DefaultFloor.
func floor() string {
	v := cfg.Getenv("GOUPTOOLCHAIN")
	if v == "" {
		return DefaultFloor
	}
	if FromToolchain(v) == "" {
		base.Fatalf("go: invalid GOUPTOOLCHAIN %q: must be a toolchain name like %s", v, DefaultFloor)
	}
	return v
}
