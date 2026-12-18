package ast

import (
	"fmt"
	"testing"
)

func TestCompoundAssignments(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		expected string
	}{
		{name: "addition", source: "var x = 6; x += 2; x;", expected: "8"},
		{name: "subtraction", source: "var x = 8; x -= 3; x;", expected: "5"},
		{name: "multiplication", source: "var x = 3; x *= 2; x;", expected: "6"},
		{name: "division", source: "var x = 8; x /= 2; x;", expected: "4"},
		{name: "modulo", source: "var x = 8; x %= 3; x;", expected: "2"},
		{name: "exponentiation", source: "var x = 2; x **= 3; x;", expected: "8"},
		{name: "left shift", source: "var x = 2; x <<= 2; x;", expected: "8"},
		{name: "right shift", source: "var x = 8; x >>= 2; x;", expected: "2"},
		{name: "bitwise and", source: "var x = 6; x &= 3; x;", expected: "2"},
		{name: "bitwise xor", source: "var x = 5; x ^= 3; x;", expected: "6"},
		{name: "bitwise or", source: "var x = 4; x |= 1; x;", expected: "5"},
		{name: "logical and", source: "var x = true; x &&= 7; x;", expected: "7"},
		{name: "logical or", source: "var x = false; x ||= 7; x;", expected: "7"},
		{name: "local variable", source: "fun update() { var x = 2; x += 3; return x; } update();", expected: "5"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := runSource(t, test.source)
			if got := fmt.Sprint(value); got != test.expected {
				t.Fatalf("got %s, want %s", got, test.expected)
			}
		})
	}
}

func TestCompoundPropertyAssignmentEvaluatesReceiverOnce(t *testing.T) {
	source := `
		class Counter {}
		var counter = Counter();
		counter.value = 2;
		var calls = 0;
		fun receiver() {
			calls += 1;
			return counter;
		}
		receiver().value += 3;
		calls;
	`
	if got := fmt.Sprint(runSource(t, source)); got != "1" {
		t.Fatalf("receiver evaluated %s times, want 1", got)
	}
}

func TestCompoundIndexedAssignments(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		expected string
	}{
		{
			name:     "list",
			source:   "var x = [1, 2, 3]; x[0] += 5; x[0];",
			expected: "6",
		},
		{
			name:     "dictionary",
			source:   `var x = {"key": 1}; x["key"] += 5; x["key"];`,
			expected: "6",
		},
		{
			name:     "buffer",
			source:   "var x = Buffer(1, 2, 3); x[0] += 5; x[0];",
			expected: "6",
		},
		{
			name:     "nested list",
			source:   "var x = [[1]]; x[0][0] += 5; x[0][0];",
			expected: "6",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value := runSource(t, test.source)
			if got := fmt.Sprint(value); got != test.expected {
				t.Fatalf("got %s, want %s", got, test.expected)
			}
		})
	}
}

func TestCompoundIndexedAssignmentEvaluatesTargetOnce(t *testing.T) {
	source := `
		var calls = 0;
		fun makeList() {
			calls += 1;
			return [1];
		}
		fun getIndex() {
			calls += 1;
			return 0;
		}
		makeList()[getIndex()] += 5;
		calls;
	`
	if got := fmt.Sprint(runSource(t, source)); got != "2" {
		t.Fatalf("target expressions evaluated %s times, want 2", got)
	}
}

func TestLogicalCompoundAssignmentsShortCircuit(t *testing.T) {
	source := `
		var andCalls = 0;
		var andValue = false;
		andValue &&= (andCalls = 1);
		var orCalls = 0;
		var orValue = true;
		orValue ||= (orCalls = 1);
		andValue == false and orValue == true and andCalls == 0 and orCalls == 0;
	`
	if got := fmt.Sprint(runSource(t, source)); got != "true" {
		t.Fatalf("got %s, want true for unchanged values and skipped right sides", got)
	}
}
