package tui

import (
	"bufio"
	"strings"
	"testing"
)

func TestGoto(t *testing.T) {
	// Row first, then column.
	if got, want := Goto(3, 7), "\x1b[7;3H"; got != want {
		t.Errorf("Goto(3, 7) = %q, want %q", got, want)
	}
}

func TestReadKey(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Key
	}{
		{"j", "j", Key{Kind: KeyRune, Rune: 'j'}},
		{"k", "k", Key{Kind: KeyRune, Rune: 'k'}},
		{"enter", "\r", Key{Kind: KeyEnter}},
		{"newline", "\n", Key{Kind: KeyEnter}},
		{"ctrl-c", "\x03", Key{Kind: KeyCtrlC}},
		{"up arrow", "\x1b[A", Key{Kind: KeyUp}},
		{"down arrow", "\x1b[B", Key{Kind: KeyDown}},
		{"right arrow", "\x1b[C", Key{Kind: KeyRight}},
		{"left arrow", "\x1b[D", Key{Kind: KeyLeft}},
		{"application mode up", "\x1bOA", Key{Kind: KeyUp}},
		{"modified up arrow", "\x1b[1;5A", Key{Kind: KeyUp}},
		{"home", "\x1b[H", Key{Kind: KeyUnknown}},
		{"multibyte rune", "é", Key{Kind: KeyRune, Rune: 'é'}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			key, err := ReadKey(bufio.NewReader(strings.NewReader(test.input)))
			if err != nil {
				t.Fatalf("ReadKey returned an error: %v", err)
			}
			if key != test.want {
				t.Errorf("ReadKey(%q) = %+v, want %+v", test.input, key, test.want)
			}
		})
	}
}

// An escape sequence must be consumed whole, so its tail is never read as a
// key press of its own.
func TestReadKeyConsumesWholeSequence(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("\x1b[1;5Hj"))

	if _, err := ReadKey(reader); err != nil {
		t.Fatalf("ReadKey returned an error: %v", err)
	}

	key, err := ReadKey(reader)
	if err != nil {
		t.Fatalf("ReadKey returned an error: %v", err)
	}
	if want := (Key{Kind: KeyRune, Rune: 'j'}); key != want {
		t.Errorf("second ReadKey = %+v, want %+v", key, want)
	}
}

func TestReadKeyAtEndOfInput(t *testing.T) {
	if _, err := ReadKey(bufio.NewReader(strings.NewReader(""))); err == nil {
		t.Error("ReadKey at the end of input did not return an error")
	}
}

func TestReadCursorPos(t *testing.T) {
	x, y, err := readCursorPos(bufio.NewReader(strings.NewReader("\x1b[12;4R")))
	if err != nil {
		t.Fatalf("readCursorPos returned an error: %v", err)
	}

	if x != 4 || y != 12 {
		t.Errorf("readCursorPos = %d, %d, want 4, 12", x, y)
	}
}

func TestReadCursorPosSkipsTypeAhead(t *testing.T) {
	x, y, err := readCursorPos(bufio.NewReader(strings.NewReader("jk\x1b[9;1R")))
	if err != nil {
		t.Fatalf("readCursorPos returned an error: %v", err)
	}

	if x != 1 || y != 9 {
		t.Errorf("readCursorPos = %d, %d, want 1, 9", x, y)
	}
}

func TestReadCursorPosMalformed(t *testing.T) {
	for _, input := range []string{"", "\x1b[R", "\x1b[12R", "\x1b[12;", "nothing at all"} {
		if _, _, err := readCursorPos(bufio.NewReader(strings.NewReader(input))); err == nil {
			t.Errorf("readCursorPos(%q) did not return an error", input)
		}
	}
}
