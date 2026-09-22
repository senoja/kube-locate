// Package tui provides the small slice of terminal control klo needs:
// the escape sequences used to draw a selection list, raw mode, and key input.
package tui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// Escape sequences. These match the output of the original implementation so
// the rendering is byte for byte identical.
const (
	Invert           = "\x1b[7m"
	Reset            = "\x1b[m"
	HideCursor       = "\x1b[?25l"
	ShowCursor       = "\x1b[?25h"
	ClearAfterCursor = "\x1b[J"
)

// Goto returns the sequence that moves the cursor to the 1 indexed column x
// and row y.
func Goto(x, y int) string {
	return fmt.Sprintf("\x1b[%d;%dH", y, x)
}

// KeyKind describes a key press. Only the keys klo acts on are distinguished;
// everything else arrives as KeyUnknown and is ignored by callers.
type KeyKind int

const (
	KeyUnknown KeyKind = iota
	KeyRune
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyEnter
	KeyCtrlC
)

// Key is a single key press. Rune is only meaningful when Kind is KeyRune.
type Key struct {
	Kind KeyKind
	Rune rune
}

// ErrNotATerminal is returned by Open when stdin and stdout are not both
// attached to a terminal, which interactive mode requires.
var ErrNotATerminal = errors.New("interactive mode requires a terminal")

// Terminal is stdin and stdout switched into raw mode.
type Terminal struct {
	in    *os.File
	out   *bufio.Writer
	keys  *bufio.Reader
	state *term.State
	fd    int
}

// Open puts the terminal into raw mode. Close must be called to restore it.
func Open() (*Terminal, error) {
	in, out := os.Stdin, os.Stdout

	fd := int(in.Fd())
	if !term.IsTerminal(fd) || !term.IsTerminal(int(out.Fd())) {
		return nil, ErrNotATerminal
	}

	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, fmt.Errorf("could not put the terminal into raw mode: %w", err)
	}

	return &Terminal{
		in:    in,
		out:   bufio.NewWriter(out),
		keys:  bufio.NewReader(in),
		state: state,
		fd:    fd,
	}, nil
}

// Close shows the cursor and restores the terminal to its original mode.
func (t *Terminal) Close() error {
	_ = t.WriteString(ShowCursor)
	flushErr := t.Flush()

	if err := term.Restore(t.fd, t.state); err != nil {
		return err
	}
	return flushErr
}

// WriteString buffers s for display. Call Flush to send it to the terminal.
func (t *Terminal) WriteString(s string) error {
	_, err := t.out.WriteString(s)
	return err
}

// Flush writes any buffered output to the terminal.
func (t *Terminal) Flush() error {
	return t.out.Flush()
}

// Size returns the width and height of the terminal in cells.
func (t *Terminal) Size() (width, height int, err error) {
	return term.GetSize(t.fd)
}

// ReadKey blocks until the next key press.
func (t *Terminal) ReadKey() (Key, error) {
	if err := t.Flush(); err != nil {
		return Key{}, err
	}
	return ReadKey(t.keys)
}

// CursorPos asks the terminal where the cursor is and returns the 1 indexed
// column and row. The reply is read from the same input stream as key presses,
// so it must be called before any keys are read.
func (t *Terminal) CursorPos() (x, y int, err error) {
	if err := t.WriteString("\x1b[6n"); err != nil {
		return 0, 0, err
	}
	if err := t.Flush(); err != nil {
		return 0, 0, err
	}
	return readCursorPos(t.keys)
}

// ReadKey decodes the next key press from r.
func ReadKey(r *bufio.Reader) (Key, error) {
	c, _, err := r.ReadRune()
	if err != nil {
		return Key{}, err
	}

	switch c {
	case '\x03': // ctrl-c
		return Key{Kind: KeyCtrlC}, nil
	case '\r', '\n':
		return Key{Kind: KeyEnter}, nil
	case '\x1b':
		return readEscape(r)
	}

	return Key{Kind: KeyRune, Rune: c}, nil
}

// readEscape decodes the remainder of an escape sequence. Sequences klo does
// not use are consumed in full and reported as KeyUnknown so that their
// trailing bytes are never mistaken for key presses.
func readEscape(r *bufio.Reader) (Key, error) {
	c, _, err := r.ReadRune()
	if err != nil {
		return Key{}, err
	}

	switch c {
	case '[': // CSI: arrow keys are ESC [ A through ESC [ D
	case 'O': // SS3: some terminals send ESC O A for the arrow keys
		final, _, err := r.ReadRune()
		if err != nil {
			return Key{}, err
		}
		return arrow(final), nil
	default:
		return Key{Kind: KeyUnknown}, nil
	}

	for {
		c, _, err := r.ReadRune()
		if err != nil {
			return Key{}, err
		}
		// Parameter and intermediate bytes precede a final byte in 0x40-0x7e.
		if c >= 0x40 && c <= 0x7e {
			return arrow(c), nil
		}
	}
}

func arrow(final rune) Key {
	switch final {
	case 'A':
		return Key{Kind: KeyUp}
	case 'B':
		return Key{Kind: KeyDown}
	case 'C':
		return Key{Kind: KeyRight}
	case 'D':
		return Key{Kind: KeyLeft}
	}
	return Key{Kind: KeyUnknown}
}

// readCursorPos parses a device status report: ESC [ row ; col R.
func readCursorPos(r *bufio.Reader) (x, y int, err error) {
	// Skip anything typed ahead of the reply.
	for {
		c, err := r.ReadByte()
		if err != nil {
			return 0, 0, cursorPosError(err)
		}
		if c == '\x1b' {
			break
		}
	}

	if c, err := r.ReadByte(); err != nil || c != '[' {
		return 0, 0, cursorPosError(err)
	}

	row, sep, err := readNumber(r)
	if err != nil {
		return 0, 0, cursorPosError(err)
	}
	if sep != ';' {
		return 0, 0, cursorPosError(nil)
	}

	col, sep, err := readNumber(r)
	if err != nil {
		return 0, 0, cursorPosError(err)
	}
	if sep != 'R' {
		return 0, 0, cursorPosError(nil)
	}

	return col, row, nil
}

func readNumber(r *bufio.Reader) (n int, terminator byte, err error) {
	digits := 0
	for {
		c, err := r.ReadByte()
		if err != nil {
			return 0, 0, err
		}
		if c < '0' || c > '9' {
			if digits == 0 {
				return 0, c, io.ErrUnexpectedEOF
			}
			return n, c, nil
		}
		n = n*10 + int(c-'0')
		digits++
	}
}

func cursorPosError(err error) error {
	if err != nil {
		return fmt.Errorf("could not read the cursor position: %w", err)
	}
	return errors.New("could not read the cursor position")
}
