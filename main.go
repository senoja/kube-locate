// Command klo is an interactive CLI to navigate Kubernetes contexts and
// namespaces.
package main

import (
	"fmt"
	"os"

	"github.com/senoja/kube-locate/internal/config"
	"github.com/senoja/kube-locate/internal/interactive"
	"github.com/senoja/kube-locate/internal/kubectl"
	"github.com/senoja/kube-locate/internal/normal"
)

const usage = `usage: klo <context> <namespace>
           <context | namespace-in-current-context>
           (no arguments for interactive mode)`

func main() {
	opt, err := config.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

	client := kubectl.New(os.Stdout, os.Stderr)

	switch opt.Mode {
	case config.Normal:
		err = normal.Run(client, opt)
	default:
		err = interactive.Run(client)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
