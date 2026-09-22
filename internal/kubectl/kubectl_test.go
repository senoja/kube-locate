package kubectl

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/senoja/kube-locate/internal/tui"
)

// stub writes a script that stands in for kubectl. It appends the arguments it
// was called with to a log, prints stdout, and exits with status. stdout is
// passed through printf %b, so escape sequences in it are expanded.
func stub(t *testing.T, stdout string, status int) (client *CLI, out, errOut *bytes.Buffer, log func() []string) {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("the kubectl stub is a shell script")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "kubectl")
	logPath := filepath.Join(dir, "args")

	script := fmt.Sprintf(`#!/bin/sh
printf '%%s\n' "$*" >> %q
printf '%%b' %q
[ %d -ne 0 ] && printf 'a kubectl error\n' >&2
exit %d
`, logPath, stdout, status, status)

	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("could not write the kubectl stub: %v", err)
	}

	out, errOut = &bytes.Buffer{}, &bytes.Buffer{}
	client = &CLI{Bin: path, Out: out, Err: errOut}

	return client, out, errOut, func() []string {
		contents, err := os.ReadFile(logPath)
		if err != nil {
			return nil
		}

		var calls []string
		for _, line := range strings.Split(strings.TrimSpace(string(contents)), "\n") {
			if line != "" {
				calls = append(calls, line)
			}
		}
		return calls
	}
}

func TestContexts(t *testing.T) {
	client, _, _, calls := stub(t, "docker-desktop\nminikube\n", 0)

	contexts, err := client.Contexts()
	if err != nil {
		t.Fatalf("Contexts returned an error: %v", err)
	}

	if want := []string{"docker-desktop", "minikube"}; fmt.Sprint(contexts) != fmt.Sprint(want) {
		t.Errorf("Contexts = %v, want %v", contexts, want)
	}
	if want := []string{"config get-contexts -o=name"}; fmt.Sprint(calls()) != fmt.Sprint(want) {
		t.Errorf("kubectl calls = %v, want %v", calls(), want)
	}
}

// kubectl prints nothing when there is nothing to list, which must not be read
// as a single nameless item.
func TestContextsEmptyOutput(t *testing.T) {
	client, _, _, _ := stub(t, "\n", 0)

	contexts, err := client.Contexts()
	if err != nil {
		t.Fatalf("Contexts returned an error: %v", err)
	}

	if len(contexts) != 0 {
		t.Errorf("Contexts = %v, want no contexts", contexts)
	}
}

func TestNamespacesForContext(t *testing.T) {
	client, _, _, calls := stub(t, "default\nkube-system\n", 0)

	namespaces, err := client.NamespacesForContext("minikube")
	if err != nil {
		t.Fatalf("NamespacesForContext returned an error: %v", err)
	}

	if want := []string{"default", "kube-system"}; fmt.Sprint(namespaces) != fmt.Sprint(want) {
		t.Errorf("NamespacesForContext = %v, want %v", namespaces, want)
	}

	want := "get namespaces --no-headers -o=custom-columns=:.metadata.name --context=minikube"
	if got := calls(); len(got) != 1 || got[0] != want {
		t.Errorf("kubectl calls = %v, want [%q]", got, want)
	}
}

func TestNamespaceForContext(t *testing.T) {
	client, _, _, calls := stub(t, `"kube-system"`, 0)

	namespace, err := client.NamespaceForContext("minikube")
	if err != nil {
		t.Fatalf("NamespaceForContext returned an error: %v", err)
	}

	if namespace != "kube-system" {
		t.Errorf("NamespaceForContext = %q, want %q", namespace, "kube-system")
	}

	want := `config view -o=jsonpath={.contexts[?(@.name=="minikube")].context.namespace}`
	if got := calls(); len(got) != 1 || got[0] != want {
		t.Errorf("kubectl calls = %v, want [%q]", got, want)
	}
}

func TestCurrentContext(t *testing.T) {
	client, _, _, calls := stub(t, "docker-desktop\n", 0)

	context, err := client.CurrentContext()
	if err != nil {
		t.Fatalf("CurrentContext returned an error: %v", err)
	}

	if context != "docker-desktop" {
		t.Errorf("CurrentContext = %q, want %q", context, "docker-desktop")
	}
	if want := []string{"config current-context"}; fmt.Sprint(calls()) != fmt.Sprint(want) {
		t.Errorf("kubectl calls = %v, want %v", calls(), want)
	}
}

func TestSetContextNamespace(t *testing.T) {
	client, out, _, calls := stub(t, "", 0)

	if err := client.SetContextNamespace("minikube", "kube-system"); err != nil {
		t.Fatalf("SetContextNamespace returned an error: %v", err)
	}

	want := []string{
		"config set-context minikube --namespace kube-system",
		"config use-context minikube",
	}
	if fmt.Sprint(calls()) != fmt.Sprint(want) {
		t.Errorf("kubectl calls = %v, want %v", calls(), want)
	}

	message := fmt.Sprintf("Working in the %s kube-system %s namespace of the %s minikube %s context.\r\n",
		tui.Invert, tui.Reset, tui.Invert, tui.Reset)
	if out.String() != message {
		t.Errorf("message = %q, want %q", out.String(), message)
	}
}

// A context with no namespace of its own is switched to without setting one.
func TestSetContextNamespaceWithoutNamespace(t *testing.T) {
	client, _, _, calls := stub(t, "", 0)

	if err := client.SetContextNamespace("minikube", ""); err != nil {
		t.Fatalf("SetContextNamespace returned an error: %v", err)
	}

	if want := []string{"config use-context minikube"}; fmt.Sprint(calls()) != fmt.Sprint(want) {
		t.Errorf("kubectl calls = %v, want %v", calls(), want)
	}
}

func TestSetContextNamespaceKeepsQuietWhenKubectlFails(t *testing.T) {
	client, out, errOut, _ := stub(t, "", 1)

	err := client.SetContextNamespace("minikube", "kube-system")
	if !errors.Is(err, ErrFailed) {
		t.Fatalf("error = %v, want %v", err, ErrFailed)
	}

	if out.Len() != 0 {
		t.Errorf("message = %q, want nothing printed when the switch fails", out.String())
	}
	if !strings.Contains(errOut.String(), "a kubectl error") {
		t.Errorf("stderr = %q, want kubectl's own error passed through", errOut.String())
	}
}

func TestMissingKubectl(t *testing.T) {
	client := &CLI{Bin: filepath.Join(t.TempDir(), "no-such-kubectl"), Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}

	if _, err := client.Contexts(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want %v", err, ErrNotFound)
	}
}
