package parser

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goFixture = `package fixture

const (
	StatusPending = iota
	StatusActive
	StatusDone
)

func Greet(name string) string {
	return "hello " + name
}
`

func TestExtractSymbolsGo(t *testing.T) {
	dir := t.TempDir()
	rel := "fixture.go"
	if err := os.WriteFile(filepath.Join(dir, rel), []byte(goFixture), 0644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	symbols, err := ExtractSymbols(context.Background(), dir, rel, "main")
	if err != nil {
		t.Fatalf("ExtractSymbols: %v", err)
	}

	var fn, cst *Symbol
	for i := range symbols {
		switch symbols[i].Type {
		case "function":
			fn = &symbols[i]
		case "const":
			cst = &symbols[i]
		}
	}

	if fn == nil {
		t.Fatal("expected a function symbol for Greet")
	}
	if fn.Symbol != "Greet" {
		t.Errorf("function symbol = %q, want %q", fn.Symbol, "Greet")
	}
	if fn.StartLine != 9 {
		t.Errorf("function StartLine = %d, want 9", fn.StartLine)
	}

	if cst == nil {
		t.Fatal("expected a const symbol for the StatusPending block")
	}
	if cst.Symbol != "StatusPending" {
		t.Errorf("const symbol = %q, want %q (first spec in the block)", cst.Symbol, "StatusPending")
	}
	if cst.StartLine != 3 {
		t.Errorf("const StartLine = %d, want 3", cst.StartLine)
	}
}

func TestExtractSymbolsNumbersDuplicateNames(t *testing.T) {
	repo := t.TempDir()
	src := "def run():\n    a = 1\n    return a\n\n\ndef run():\n    b = 2\n    return b\n"
	if err := os.WriteFile(filepath.Join(repo, "a.py"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	syms, err := ExtractSymbols(context.Background(), repo, "a.py", "main")
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, s := range syms {
		names = append(names, s.Symbol)
	}
	if got := strings.Join(names, ","); got != "run,run#2" {
		t.Errorf("symbols = %q, want %q", got, "run,run#2")
	}
}
