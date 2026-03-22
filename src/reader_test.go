package fzf

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/junegunn/fzf/src/util"
)

func TestReadFromCommand(t *testing.T) {
	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")
	reader := NewReader(
		func(s []byte) bool { strs = append(strs, string(s)); return true },
		eb, exec, false, true)

	reader.startEventPoller()

	// Check EventBox
	if eb.Peek(EvtReadNew) {
		t.Error("EvtReadNew should not be set yet")
	}

	// Normal command
	counter := 0
	ready := func() {
		counter++
	}
	reader.fin(reader.readFromCommand(`echo abc&&echo def`, nil, ready))
	if len(strs) != 2 || strs[0] != "abc" || strs[1] != "def" || counter != 1 {
		t.Errorf("%s", strs)
	}

	// Check EventBox again
	eb.WaitFor(EvtReadFin)

	// Wait should return immediately
	eb.Wait(func(events *util.Events) {
		events.Clear()
	})

	// EventBox is cleared
	if eb.Peek(EvtReadNew) {
		t.Error("EvtReadNew should not be set yet")
	}

	// Make sure that event poller is finished
	time.Sleep(readerPollIntervalMax)

	// Restart event poller
	reader.startEventPoller()

	// Failing command
	reader.fin(reader.readFromCommand(`no-such-command`, nil, ready))
	strs = []string{}
	if len(strs) > 0 || counter != 2 {
		t.Errorf("%s", strs)
	}

	// Check EventBox again
	if eb.Peek(EvtReadNew) {
		t.Error("Command failed. EvtReadNew should not be set")
	}
	if !eb.Peek(EvtReadFin) {
		t.Error("EvtReadFin should be set")
	}
}

func TestTrimPath(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{".", "."},
		{"./foo", "foo"},
		{".\\foo", "foo"},
		{"././foo", "foo"},
		{".\\./foo", "foo"},
		{"foo", "foo"},
		{"foo/bar", "foo/bar"},
		{"./foo/bar", "foo/bar"},
		{".\\foo\\bar", "foo\\bar"},
		{"", "."},
		{".", "."},
	}

	for _, tc := range tests {
		result := trimPath(tc.input)
		if result != tc.expected {
			t.Errorf("trimPath(%q) = %q, expected %q", tc.input, result, tc.expected)
		}
	}
}

func TestReaderNulDelimiter(t *testing.T) {
	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")
	reader := NewReader(
		func(s []byte) bool { strs = append(strs, string(s)); return true },
		eb, exec, true, true)

	reader.startEventPoller()

	input := "foo\x00bar\x00baz with spaces\x00"
	reader.feed(bytes.NewReader([]byte(input)))

	expected := []string{"foo", "bar", "baz with spaces"}
	if len(strs) != len(expected) {
		t.Errorf("Expected %d items, got %d: %v", len(expected), len(strs), strs)
	}
	for i, exp := range expected {
		if strs[i] != exp {
			t.Errorf("Item %d: expected %q, got %q", i, exp, strs[i])
		}
	}
}

func TestReaderEmptyInput(t *testing.T) {
	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")
	reader := NewReader(
		func(s []byte) bool {
			if len(s) > 0 {
				strs = append(strs, string(s))
			}
			return true
		},
		eb, exec, false, true)

	reader.feed(bytes.NewReader([]byte{}))

	if len(strs) != 0 {
		t.Errorf("Expected 0 items for empty input, got %d", len(strs))
	}
}

func TestReaderSingleLineNoNewline(t *testing.T) {
	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")
	reader := NewReader(
		func(s []byte) bool {
			strs = append(strs, string(s))
			return true
		},
		eb, exec, false, true)

	reader.feed(bytes.NewReader([]byte("single line without newline")))

	if len(strs) != 1 || strs[0] != "single line without newline" {
		t.Errorf("Expected single item, got %v", strs)
	}
}

func TestReaderMultilineInput(t *testing.T) {
	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")
	reader := NewReader(
		func(s []byte) bool {
			strs = append(strs, string(s))
			return true
		},
		eb, exec, false, true)

	input := "line1\nline2\nline3\n"
	reader.feed(bytes.NewReader([]byte(input)))

	expected := []string{"line1", "line2", "line3"}
	if len(strs) != len(expected) {
		t.Errorf("Expected %d items, got %d", len(expected), len(strs))
	}
	for i, exp := range expected {
		if strs[i] != exp {
			t.Errorf("Item %d: expected %q, got %q", i, exp, strs[i])
		}
	}
}

func TestReaderLongLine(t *testing.T) {
	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")
	reader := NewReader(
		func(s []byte) bool {
			strs = append(strs, string(s))
			return true
		},
		eb, exec, false, true)

	longLine := strings.Repeat("a", 10000)
	input := longLine + "\n"
	reader.feed(bytes.NewReader([]byte(input)))

	if len(strs) != 1 || strs[0] != longLine {
		t.Errorf("Expected single long line, got len=%d, match=%v", len(strs), strs[0] == longLine)
	}
}

func TestReaderWithCR(t *testing.T) {
	if !util.IsWindows() {
		t.Skip("CR trimming only applies on Windows")
	}

	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")

	reader := NewReader(
		func(s []byte) bool {
			strs = append(strs, string(s))
			return true
		},
		eb, exec, false, true)

	input := "line1\r\nline2\r\n"
	reader.feed(bytes.NewReader([]byte(input)))

	expected := []string{"line1", "line2"}
	if len(strs) != len(expected) {
		t.Errorf("Expected %d items, got %d", len(expected), len(strs))
	}
	for i, exp := range expected {
		if strs[i] != exp {
			t.Errorf("Item %d: expected %q, got %q", i, exp, strs[i])
		}
	}
}
