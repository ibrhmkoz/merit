package assert_test

import (
	"testing"

	"github.com/ibrhmkoz/merit/internal/assert"
)

type text string

func (s text) String() string { return string(s) }

type spyTB struct {
	testing.TB
	errors int
}

func (s *spyTB) Helper()                   {}
func (s *spyTB) Errorf(string, ...any)     { s.errors++ }

func TestPrints(t *testing.T) {
	assert.Prints(t, text("a\n  b\n"), `
		a
		  b
	`)
	assert.Prints(t, text(""), "")

	// Trailing spaces or a missing trailing newline in actual output must fail.
	spy := &spyTB{TB: t}
	assert.Prints(spy, text("a \n"), `
		a
	`)
	if spy.errors != 1 {
		t.Fatalf("trailing space in actual output: got %d errors, want 1", spy.errors)
	}

	spy = &spyTB{TB: t}
	assert.Prints(spy, text("a"), `
		a
	`)
	if spy.errors != 1 {
		t.Fatalf("missing trailing newline in actual output: got %d errors, want 1", spy.errors)
	}
}
