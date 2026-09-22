// Package normal switches straight to the context and namespace named on the
// command line.
package normal

import (
	"errors"
	"fmt"
	"slices"

	"github.com/senoja/kube-locate/internal/config"
	"github.com/senoja/kube-locate/internal/kubectl"
)

// ErrUnknown is returned when a single argument matches neither a context nor
// a namespace in the current context.
var ErrUnknown = errors.New("context (or namespace in the current context) does not exist")

// Run switches to the context and namespace in opt.
//
// Every name is checked against the kubeconfig and the cluster before kubectl
// is asked to change anything, because "kubectl config set-context" silently
// creates a context when handed a name that does not exist. Passing a
// misspelled context, a misspelled namespace, or the two the wrong way round
// is an error here rather than a new entry in the user's kubeconfig.
func Run(client kubectl.Client, opt config.Opt) error {
	if opt.Arg1 == "" {
		return nil
	}

	contexts, err := client.Contexts()
	if err != nil {
		return err
	}

	if opt.Arg2 != "" {
		return switchTo(client, contexts, opt.Arg1, opt.Arg2)
	}

	return switchToEither(client, contexts, opt.Arg1)
}

// switchTo handles "klo <context> <namespace>".
func switchTo(client kubectl.Client, contexts []string, context, namespace string) error {
	if !slices.Contains(contexts, context) {
		return unknownContext(client, contexts, context, namespace)
	}

	namespaces, err := client.NamespacesForContext(context)
	if err != nil {
		return err
	}

	if !slices.Contains(namespaces, namespace) {
		return fmt.Errorf("namespace %q does not exist in the %s context", namespace, context)
	}

	return client.SetContextNamespace(context, namespace)
}

// switchToEither handles "klo <context | namespace-in-current-context>".
func switchToEither(client kubectl.Client, contexts []string, name string) error {
	if slices.Contains(contexts, name) {
		namespace, err := client.NamespaceForContext(name)
		if err != nil {
			return err
		}

		return client.SetContextNamespace(name, namespace)
	}

	currentContext, err := client.CurrentContext()
	if err != nil {
		return err
	}

	namespaces, err := client.NamespacesForContext(currentContext)
	if err != nil {
		return err
	}

	if slices.Contains(namespaces, name) {
		return client.SetContextNamespace(currentContext, name)
	}

	return ErrUnknown
}

// unknownContext explains why the first argument is not a context, pointing
// out the common case of the two arguments being the wrong way round.
func unknownContext(client kubectl.Client, contexts []string, first, second string) error {
	if slices.Contains(contexts, second) && isNamespaceIn(client, second, first) {
		return fmt.Errorf("context %q does not exist: did you mean klo %s %s?", first, second, first)
	}

	return fmt.Errorf("context %q does not exist", first)
}

// isNamespaceIn reports whether name is a namespace in context. A cluster that
// cannot be reached just means no suggestion is made.
func isNamespaceIn(client kubectl.Client, context, name string) bool {
	namespaces, err := client.NamespacesForContext(context)
	if err != nil {
		return false
	}

	return slices.Contains(namespaces, name)
}
