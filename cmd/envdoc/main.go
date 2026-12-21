// Command envdoc is the entry point for
//
//	go install github.com/MayR-Labs/envdoc-go/cmd/envdoc@latest
//
// which names the binary after this directory.
package main

import "github.com/MayR-Labs/envdoc-go/internal/cli"

func main() {
	cli.Execute()
}
