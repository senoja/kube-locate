// Package interactive presents the contexts and then the namespaces as lists
// to pick from.
package interactive

import (
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/senoja/kube-locate/internal/kubectl"
	"github.com/senoja/kube-locate/internal/tui"
)

// Screen is the part of the terminal interactive mode draws on.
type Screen interface {
	WriteString(s string) error
	Flush() error
	CursorPos() (x, y int, err error)
	Size() (width, height int, err error)
	ReadKey() (tui.Key, error)
}

// Run lets the user pick a context and then a namespace within it.
func Run(client kubectl.Client) error {
	terminal, err := tui.Open()
	if err != nil {
		return err
	}
	defer terminal.Close()

	return run(client, terminal)
}

func run(client kubectl.Client, screen Screen) error {
	contexts, err := client.Contexts()
	if err != nil {
		return err
	}
	if len(contexts) == 0 {
		return errors.New("no contexts found in the kubeconfig")
	}

	currentContext, err := client.CurrentContext()
	if err != nil {
		return err
	}

	namespaces, err := client.NamespacesForContext(currentContext)
	if err != nil {
		return err
	}

	currentNamespace, err := client.NamespaceForContext(currentContext)
	if err != nil {
		return err
	}

	if err := screen.WriteString(tui.HideCursor); err != nil {
		return err
	}

	// Draw from wherever the cursor already is, clearing whatever the shell
	// left below it.
	x, y, err := screen.CursorPos()
	if err != nil {
		return err
	}
	if err := clear(screen, x, y); err != nil {
		return err
	}

	selectedContext, picked, err := selection(screen, x, y, contexts, currentContext)
	if err != nil || !picked {
		return err
	}

	if selectedContext != currentContext {
		if namespaces, err = client.NamespacesForContext(selectedContext); err != nil {
			return err
		}
		if currentNamespace, err = client.NamespaceForContext(selectedContext); err != nil {
			return err
		}
	}

	if len(namespaces) == 0 {
		return fmt.Errorf("no namespaces found in the %s context", selectedContext)
	}

	selectedNamespace, picked, err := selection(screen, x, y, namespaces, currentNamespace)
	if err != nil || !picked {
		return err
	}

	return client.SetContextNamespace(selectedContext, selectedNamespace)
}

// selection draws items at the cursor and moves through them until the user
// picks one with enter or gives up with ctrl-c.
func selection(screen Screen, x, y int, items []string, startingItem string) (string, bool, error) {
	list := newDisplayList(items, startingItem)

	if err := list.render(screen); err != nil {
		return "", false, err
	}
	if err := screen.Flush(); err != nil {
		return "", false, err
	}

	y = adjustForScroll(screen, y, len(items))

	for {
		key, err := screen.ReadKey()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return "", false, nil
			}
			return "", false, err
		}

		if err := clear(screen, x, y); err != nil {
			return "", false, err
		}

		switch {
		case key.Kind == tui.KeyDown, key.Kind == tui.KeyRune && key.Rune == 'j':
			list.next()
		case key.Kind == tui.KeyUp, key.Kind == tui.KeyRune && key.Rune == 'k':
			list.previous()
		case key.Kind == tui.KeyEnter:
			return list.current(), true, nil
		case key.Kind == tui.KeyCtrlC:
			return "", false, nil
		}

		if err := list.render(screen); err != nil {
			return "", false, err
		}
		if err := screen.Flush(); err != nil {
			return "", false, err
		}
	}
}

// adjustForScroll moves the anchor row up by however far printing the list
// scrolled the terminal.
func adjustForScroll(screen Screen, y, items int) int {
	_, height, err := screen.Size()
	if err != nil {
		return y
	}

	if scrolled := y + items - height; scrolled > 0 {
		y -= scrolled
	}

	if y < 1 {
		return 1
	}

	return y
}

func clear(screen Screen, x, y int) error {
	if err := screen.WriteString(tui.Goto(x, y) + tui.ClearAfterCursor); err != nil {
		return err
	}

	return screen.Flush()
}

// displayList is a list of items with one of them highlighted.
type displayList struct {
	items  []string
	cursor int
}

func newDisplayList(items []string, startingItem string) *displayList {
	cursor := slices.Index(items, startingItem)
	if cursor < 0 {
		cursor = 0
	}

	return &displayList{items: items, cursor: cursor}
}

func (l *displayList) current() string {
	return l.items[l.cursor]
}

// next moves the highlight down, wrapping around at the end of the list.
func (l *displayList) next() {
	if l.cursor == len(l.items)-1 {
		l.cursor = 0
		return
	}

	l.cursor++
}

// previous moves the highlight up, wrapping around at the start of the list.
func (l *displayList) previous() {
	if l.cursor == 0 {
		l.cursor = len(l.items) - 1
		return
	}

	l.cursor--
}

func (l *displayList) render(screen Screen) error {
	for i, item := range l.items {
		line := fmt.Sprintf(" %s \r\n", item)
		if i == l.cursor {
			line = fmt.Sprintf("%s %s %s \r\n", tui.Invert, item, tui.Reset)
		}

		if err := screen.WriteString(line); err != nil {
			return err
		}
	}

	return nil
}
