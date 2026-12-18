package ast

import (
	"testing"

	"github.com/AlanLuu/lox/scanner"
)

func runSource(t *testing.T, source string) any {
	t.Helper()
	scanner := scanner.NewScanner(source)
	if err := scanner.ScanTokens(); err != nil {
		t.Fatal(err)
	}
	statements, err := NewParser(scanner.Tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	interpreter := NewInterpreter()
	if err := NewResolver(interpreter).Resolve(statements); err != nil {
		t.Fatal(err)
	}
	value, err := interpreter.InterpretReturnLast(statements)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
