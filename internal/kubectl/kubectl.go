// Package kubectl runs the kubectl binary and parses what it prints.
package kubectl

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/senoja/kube-locate/internal/tui"
)

// Client is the set of kubectl operations klo needs.
type Client interface {
	// Contexts lists the contexts in the kubeconfig.
	Contexts() ([]string, error)
	// CurrentContext is the context kubectl is pointed at.
	CurrentContext() (string, error)
	// NamespacesForContext lists the namespaces in a context's cluster.
	NamespacesForContext(context string) ([]string, error)
	// NamespaceForContext is the namespace the kubeconfig records for a
	// context. It is empty when the context does not set one.
	NamespaceForContext(context string) (string, error)
	// SetContextNamespace points kubectl at a context and namespace and
	// reports where the user ended up.
	SetContextNamespace(context, namespace string) error
}

var (
	// ErrNotFound is returned when the kubectl binary is not on the path.
	ErrNotFound = errors.New("could not find kubectl executable in path")
	// ErrFailed is returned when kubectl runs but exits unsuccessfully.
	ErrFailed = errors.New("could not invoke kubectl - is the cluster accessible?")
)

// CLI implements Client by shelling out to kubectl.
type CLI struct {
	// Bin is the kubectl executable. New sets it to "kubectl".
	Bin string
	// Out receives the confirmation message.
	Out io.Writer
	// Err receives kubectl's own error output.
	Err io.Writer
}

// New returns a CLI that runs kubectl from the path.
func New(out, errOut io.Writer) *CLI {
	return &CLI{Bin: "kubectl", Out: out, Err: errOut}
}

// Contexts lists the contexts in the kubeconfig.
func (c *CLI) Contexts() ([]string, error) {
	return c.lines("config", "get-contexts", "-o=name")
}

// CurrentContext is the context kubectl is pointed at.
func (c *CLI) CurrentContext() (string, error) {
	return c.value("config", "current-context")
}

// NamespacesForContext lists the namespaces in a context's cluster.
func (c *CLI) NamespacesForContext(context string) ([]string, error) {
	return c.lines("get", "namespaces", "--no-headers",
		"-o=custom-columns=:.metadata.name", "--context="+context)
}

// NamespaceForContext is the namespace the kubeconfig records for a context.
func (c *CLI) NamespaceForContext(context string) (string, error) {
	jsonpath := fmt.Sprintf("-o=jsonpath={.contexts[?(@.name==%q)].context.namespace}", context)
	return c.value("config", "view", jsonpath)
}

// SetContextNamespace points kubectl at a context and namespace.
//
// The context must already exist: "kubectl config set-context" creates a
// context when given an unknown name, so callers validate both names first.
func (c *CLI) SetContextNamespace(context, namespace string) error {
	if namespace != "" {
		if _, err := c.run("config", "set-context", context, "--namespace", namespace); err != nil {
			return err
		}
	}

	if _, err := c.run("config", "use-context", context); err != nil {
		return err
	}

	fmt.Fprintf(c.writer(c.Out), "Working in the %s %s %s namespace of the %s %s %s context.\r\n",
		tui.Invert, namespace, tui.Reset, tui.Invert, context, tui.Reset)

	return nil
}

// lines runs kubectl and returns its output split into non empty lines.
func (c *CLI) lines(args ...string) ([]string, error) {
	out, err := c.run(args...)
	if err != nil {
		return nil, err
	}

	var list []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			list = append(list, line)
		}
	}

	return list, nil
}

// value runs kubectl and returns its output as a single unquoted line.
func (c *CLI) value(args ...string) (string, error) {
	out, err := c.run(args...)
	if err != nil {
		return "", err
	}

	return strings.Trim(strings.TrimSpace(string(out)), `"'`), nil
}

// writer falls back to discarding output when a destination is not set.
func (c *CLI) writer(w io.Writer) io.Writer {
	if w == nil {
		return io.Discard
	}

	return w
}

func (c *CLI) run(args ...string) ([]byte, error) {
	bin := c.Bin
	if bin == "" {
		bin = "kubectl"
	}

	var stdout, stderr bytes.Buffer

	cmd := exec.Command(bin, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return nil, ErrNotFound
		}

		fmt.Fprintln(c.writer(c.Err), stderr.String())

		return nil, ErrFailed
	}

	return stdout.Bytes(), nil
}
