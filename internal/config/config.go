// Package config turns the command line arguments into the mode klo runs in.
package config

import "errors"

// Mode is how klo was invoked.
type Mode int

const (
	// Interactive presents the contexts and then the namespaces as lists.
	Interactive Mode = iota
	// Normal switches straight to the context and namespace given as arguments.
	Normal
)

// Opt is the parsed command line.
type Opt struct {
	// Arg1 is a context name, or a namespace in the current context when
	// Arg2 is empty.
	Arg1 string
	// Arg2 is a namespace in the Arg1 context. It is empty when only one
	// argument was given.
	Arg2 string
	Mode Mode
}

var (
	errHelp    = errors.New("invalid context name")
	errTooMany = errors.New("received too many arguments")
)

// Parse reads the arguments after the executable name. Any error means the
// usage message should be shown.
func Parse(args []string) (Opt, error) {
	if len(args) == 0 {
		return Opt{Mode: Interactive}, nil
	}

	if len(args) > 2 {
		return Opt{}, errTooMany
	}

	if args[0] == "-h" || args[0] == "--help" {
		return Opt{}, errHelp
	}

	opt := Opt{Arg1: args[0], Mode: Normal}
	if len(args) == 2 {
		opt.Arg2 = args[1]
	}

	return opt, nil
}
