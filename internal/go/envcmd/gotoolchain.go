package envcmd

import (
	"fmt"
	"os"
	"strings"

	"geomys.org/goup/internal/go/base"
	"geomys.org/goup/internal/go/cfg"
	"geomys.org/goup/internal/go/gover"
)

// RunToolchainEnv handles single-variable "go env" commands for GOTOOLCHAIN
// and GOUPTOOLCHAIN directly in goup, without invoking a toolchain:
//
//	go env KEY
//	go env -w KEY=value
//	go env -u KEY
//
// It reports whether args matched one of these commands.
//
// Handling these before toolchain selection guarantees a broken setting can
// always be inspected or fixed without first needing a working toolchain.
// Upstream cmd/go similarly special-cases the first two forms for GOTOOLCHAIN;
// goup also handles -u and GOUPTOOLCHAIN, which upstream toolchains don't know.
func RunToolchainEnv(args []string) bool {
	switch {
	case len(args) == 2 && args[0] == "env" && args[1] == "GOTOOLCHAIN":
		fmt.Println(cfg.Getenv("GOTOOLCHAIN"))

	case len(args) == 2 && args[0] == "env" && args[1] == "GOUPTOOLCHAIN":
		// Print the effective floor (DefaultFloor when GOUPTOOLCHAIN is unset).
		fmt.Println(gover.LocalToolchain())

	case len(args) == 3 && args[0] == "env" && args[1] == "-w" &&
		(strings.HasPrefix(args[2], "GOTOOLCHAIN=") || strings.HasPrefix(args[2], "GOUPTOOLCHAIN=")):
		// Like runEnvW.
		key, val, _ := strings.Cut(args[2], "=")
		if err := checkEnvWrite(key, val); err != nil {
			base.Fatal(err)
		}
		if osVal := os.Getenv(key); osVal != "" && osVal != val {
			fmt.Fprintf(os.Stderr, "warning: go env -w %s=... does not override conflicting OS environment variable\n", key)
		}
		updateEnvFile(map[string]string{key: val}, nil)

	case len(args) == 3 && args[0] == "env" && args[1] == "-u" && (args[2] == "GOTOOLCHAIN" || args[2] == "GOUPTOOLCHAIN"):
		// Like runEnvU.
		if err := checkEnvWrite(args[2], ""); err != nil {
			base.Fatal(err)
		}
		updateEnvFile(nil, map[string]bool{args[2]: true})

	default:
		return false
	}
	return true
}
