package normal

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/senoja/kube-locate/internal/config"
)

// fakeClient stands in for kubectl and records every switch it is asked to
// make, so a test can assert that nothing was changed.
type fakeClient struct {
	contexts       []string
	currentContext string
	namespaces     map[string][]string
	contextNS      map[string]string

	err      error
	switches []string
}

func newFakeClient() *fakeClient {
	return &fakeClient{
		contexts:       []string{"docker-desktop", "minikube"},
		currentContext: "docker-desktop",
		namespaces: map[string][]string{
			"docker-desktop": {"default", "kube-system", "kube-public"},
			"minikube":       {"default", "kube-system", "monitoring"},
		},
		contextNS: map[string]string{
			"docker-desktop": "default",
			"minikube":       "monitoring",
		},
	}
}

func (f *fakeClient) Contexts() ([]string, error) {
	return f.contexts, f.err
}

func (f *fakeClient) CurrentContext() (string, error) {
	return f.currentContext, f.err
}

func (f *fakeClient) NamespacesForContext(context string) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.namespaces[context], nil
}

func (f *fakeClient) NamespaceForContext(context string) (string, error) {
	return f.contextNS[context], f.err
}

func (f *fakeClient) SetContextNamespace(context, namespace string) error {
	if f.err != nil {
		return f.err
	}
	f.switches = append(f.switches, context+"/"+namespace)
	return nil
}

func TestRunSwitchesToContextAndNamespace(t *testing.T) {
	client := newFakeClient()

	if err := Run(client, config.Opt{Arg1: "minikube", Arg2: "monitoring", Mode: config.Normal}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	want := []string{"minikube/monitoring"}
	if fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

// A context is only ever created by kubectl config set-context. These are the
// invocations that used to reach it with a name that is not a context.
func TestRunNeverCreatesAContext(t *testing.T) {
	tests := []struct {
		name       string
		arg1, arg2 string
		wantErr    string
	}{
		{
			name: "context and namespace the wrong way round",
			arg1: "kube-system", arg2: "docker-desktop",
			wantErr: "did you mean klo docker-desktop kube-system?",
		},
		{
			name: "misspelled context",
			arg1: "docker-deskop", arg2: "kube-system",
			wantErr: `context "docker-deskop" does not exist`,
		},
		{
			name: "misspelled namespace",
			arg1: "docker-desktop", arg2: "kube-sistem",
			wantErr: `namespace "kube-sistem" does not exist in the docker-desktop context`,
		},
		{
			name: "namespace from another context",
			arg1: "docker-desktop", arg2: "monitoring",
			wantErr: `namespace "monitoring" does not exist in the docker-desktop context`,
		},
		{
			name: "two namespaces",
			arg1: "kube-system", arg2: "default",
			wantErr: `context "kube-system" does not exist`,
		},
		{
			name: "two contexts",
			arg1: "minikube", arg2: "docker-desktop",
			wantErr: `namespace "docker-desktop" does not exist in the minikube context`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := newFakeClient()

			err := Run(client, config.Opt{Arg1: test.arg1, Arg2: test.arg2, Mode: config.Normal})
			if err == nil {
				t.Fatalf("klo %s %s did not return an error", test.arg1, test.arg2)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, test.wantErr)
			}
			if len(client.switches) != 0 {
				t.Errorf("kubeconfig was changed: %v, want no change", client.switches)
			}
		})
	}
}

func TestRunSingleArgumentContext(t *testing.T) {
	client := newFakeClient()

	if err := Run(client, config.Opt{Arg1: "minikube", Mode: config.Normal}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	// The namespace comes from the context's own kubeconfig entry.
	want := []string{"minikube/monitoring"}
	if fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

func TestRunSingleArgumentNamespaceInCurrentContext(t *testing.T) {
	client := newFakeClient()

	if err := Run(client, config.Opt{Arg1: "kube-public", Mode: config.Normal}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	want := []string{"docker-desktop/kube-public"}
	if fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

func TestRunSingleArgumentUnknown(t *testing.T) {
	client := newFakeClient()

	err := Run(client, config.Opt{Arg1: "nonsense", Mode: config.Normal})
	if !errors.Is(err, ErrUnknown) {
		t.Fatalf("error = %v, want %v", err, ErrUnknown)
	}
	if len(client.switches) != 0 {
		t.Errorf("kubeconfig was changed: %v, want no change", client.switches)
	}
}

// A context is preferred over a namespace of the same name, so that a cluster
// with a namespace named after another context stays reachable.
func TestRunSingleArgumentPrefersContext(t *testing.T) {
	client := newFakeClient()
	client.contexts = append(client.contexts, "shared-name")
	client.contextNS["shared-name"] = "default"
	client.namespaces["docker-desktop"] = append(client.namespaces["docker-desktop"], "shared-name")

	if err := Run(client, config.Opt{Arg1: "shared-name", Mode: config.Normal}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	want := []string{"shared-name/default"}
	if fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

func TestRunReportsKubectlErrors(t *testing.T) {
	client := newFakeClient()
	client.err = errors.New("could not find kubectl executable in path")

	err := Run(client, config.Opt{Arg1: "minikube", Arg2: "monitoring", Mode: config.Normal})
	if !errors.Is(err, client.err) {
		t.Fatalf("error = %v, want %v", err, client.err)
	}
}

func TestRunWithoutArgumentsDoesNothing(t *testing.T) {
	client := newFakeClient()

	if err := Run(client, config.Opt{Mode: config.Normal}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}
	if len(client.switches) != 0 {
		t.Errorf("kubeconfig was changed: %v, want no change", client.switches)
	}
}
