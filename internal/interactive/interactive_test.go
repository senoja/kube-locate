package interactive

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/senoja/kube-locate/internal/tui"
)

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
			"docker-desktop": {"default", "kube-system"},
			"minikube":       {"default", "monitoring"},
		},
		contextNS: map[string]string{
			"docker-desktop": "default",
			"minikube":       "monitoring",
		},
	}
}

func (f *fakeClient) Contexts() ([]string, error) { return f.contexts, f.err }

func (f *fakeClient) CurrentContext() (string, error) { return f.currentContext, f.err }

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

// fakeScreen replays key presses and records everything drawn.
type fakeScreen struct {
	keys   []tui.Key
	drawn  strings.Builder
	x, y   int
	width  int
	height int
}

func newFakeScreen(keys ...tui.Key) *fakeScreen {
	return &fakeScreen{keys: keys, x: 1, y: 5, width: 80, height: 24}
}

func (s *fakeScreen) WriteString(text string) error {
	s.drawn.WriteString(text)
	return nil
}

func (s *fakeScreen) Flush() error { return nil }

func (s *fakeScreen) CursorPos() (int, int, error) { return s.x, s.y, nil }

func (s *fakeScreen) Size() (int, int, error) { return s.width, s.height, nil }

func (s *fakeScreen) ReadKey() (tui.Key, error) {
	if len(s.keys) == 0 {
		return tui.Key{}, errors.New("interactive mode asked for more keys than the test provides")
	}

	key := s.keys[0]
	s.keys = s.keys[1:]

	return key, nil
}

var (
	enter    = tui.Key{Kind: tui.KeyEnter}
	ctrlC    = tui.Key{Kind: tui.KeyCtrlC}
	down     = tui.Key{Kind: tui.KeyDown}
	up       = tui.Key{Kind: tui.KeyUp}
	keyJ     = tui.Key{Kind: tui.KeyRune, Rune: 'j'}
	keyK     = tui.Key{Kind: tui.KeyRune, Rune: 'k'}
	keyOther = tui.Key{Kind: tui.KeyRune, Rune: 'z'}
)

// Enter on both lists takes the context that is already current and its own
// namespace, which is where each list starts.
func TestRunSelectsTheCurrentContextAndNamespace(t *testing.T) {
	client := newFakeClient()

	if err := run(client, newFakeScreen(enter, enter)); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	if want := []string{"docker-desktop/default"}; fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

// Moving down onto another context reloads that context's namespaces.
func TestRunSelectsAnotherContext(t *testing.T) {
	client := newFakeClient()

	// j moves to minikube; its namespaces are default and monitoring, and the
	// list starts on monitoring because that is the context's namespace.
	if err := run(client, newFakeScreen(keyJ, enter, keyK, enter)); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	if want := []string{"minikube/default"}; fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

func TestRunMovesWithTheArrowKeys(t *testing.T) {
	client := newFakeClient()

	if err := run(client, newFakeScreen(down, enter, up, enter)); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	if want := []string{"minikube/default"}; fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

// The highlight wraps around at both ends of the list.
func TestRunWrapsAroundTheList(t *testing.T) {
	client := newFakeClient()

	// Up from the first context wraps to the last one.
	if err := run(client, newFakeScreen(keyK, enter, enter)); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	if want := []string{"minikube/monitoring"}; fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

func TestRunIgnoresOtherKeys(t *testing.T) {
	client := newFakeClient()

	if err := run(client, newFakeScreen(keyOther, enter, keyOther, enter)); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	if want := []string{"docker-desktop/default"}; fmt.Sprint(client.switches) != fmt.Sprint(want) {
		t.Errorf("switches = %v, want %v", client.switches, want)
	}
}

func TestRunCancelled(t *testing.T) {
	for _, test := range []struct {
		name string
		keys []tui.Key
	}{
		{"at the context list", []tui.Key{ctrlC}},
		{"at the namespace list", []tui.Key{enter, ctrlC}},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newFakeClient()

			if err := run(client, newFakeScreen(test.keys...)); err != nil {
				t.Fatalf("run returned an error: %v", err)
			}
			if len(client.switches) != 0 {
				t.Errorf("kubeconfig was changed: %v, want no change", client.switches)
			}
		})
	}
}

// The list is drawn from the cursor with the starting item highlighted, and
// each redraw is preceded by a jump back to where it started.
func TestRunDrawsTheList(t *testing.T) {
	client := newFakeClient()
	screen := newFakeScreen(keyJ, enter, enter)

	if err := run(client, screen); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	drawn := screen.drawn.String()

	for _, want := range []string{
		tui.HideCursor,
		tui.Goto(1, 5) + tui.ClearAfterCursor,
		tui.Invert + " docker-desktop " + tui.Reset + " \r\n",
		" minikube \r\n",
		tui.Invert + " minikube " + tui.Reset + " \r\n",
	} {
		if !strings.Contains(drawn, want) {
			t.Errorf("the screen does not contain %q", want)
		}
	}
}

// A list that runs past the bottom of the terminal scrolls it, so the row the
// list was drawn from moves up.
func TestSelectionFollowsAScrollingTerminal(t *testing.T) {
	screen := newFakeScreen(enter)
	screen.y, screen.height = 20, 24

	items := []string{"one", "two", "three", "four", "five", "six", "seven", "eight"}
	if _, _, err := selection(screen, 1, screen.y, items, "one"); err != nil {
		t.Fatalf("selection returned an error: %v", err)
	}

	// 20 + 8 items - 24 rows means the terminal scrolled by 4.
	if want := tui.Goto(1, 16); !strings.Contains(screen.drawn.String(), want) {
		t.Errorf("the screen does not redraw from %q", want)
	}
}

func TestSelectionClampsToTheTopOfTheTerminal(t *testing.T) {
	screen := newFakeScreen(enter)
	screen.y, screen.height = 3, 5

	items := []string{"one", "two", "three", "four", "five", "six", "seven", "eight"}
	if _, _, err := selection(screen, 1, screen.y, items, "one"); err != nil {
		t.Fatalf("selection returned an error: %v", err)
	}

	if want := tui.Goto(1, 1); !strings.Contains(screen.drawn.String(), want) {
		t.Errorf("the screen does not redraw from %q", want)
	}
}

func TestRunWithoutContexts(t *testing.T) {
	client := newFakeClient()
	client.contexts = nil

	err := run(client, newFakeScreen())
	if err == nil {
		t.Fatal("run did not return an error when there are no contexts")
	}
	if !strings.Contains(err.Error(), "no contexts") {
		t.Errorf("error = %q, want it to mention that there are no contexts", err)
	}
}

func TestRunWithoutNamespaces(t *testing.T) {
	client := newFakeClient()
	client.namespaces["docker-desktop"] = nil

	err := run(client, newFakeScreen(enter))
	if err == nil {
		t.Fatal("run did not return an error when there are no namespaces")
	}
	if !strings.Contains(err.Error(), "no namespaces") {
		t.Errorf("error = %q, want it to mention that there are no namespaces", err)
	}
}

func TestRunReportsKubectlErrors(t *testing.T) {
	client := newFakeClient()
	client.err = errors.New("could not invoke kubectl - is the cluster accessible?")

	if err := run(client, newFakeScreen()); !errors.Is(err, client.err) {
		t.Fatalf("error = %v, want %v", err, client.err)
	}
}
