// Native build of git-wrapped: one static binary, no Node.js needed.
package main

import (
	"os"

	"github.com/Nintoryan/git-wrapped/internal/wrapped"
)

func main() {
	os.Exit(wrapped.Main(os.Args[1:], os.Stdout, os.Stderr))
}
