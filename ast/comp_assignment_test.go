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

func TestIncrementAndDecrement(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		expected string
	}{
		{
			name:     "prefix increment and postfix result",
			source:   "var x = 1; var old = x++; var current = ++x; old * 10 + current;",
			expected: "13",
		},
		{
			name:     "prefix decrement and postfix result",
			source:   "var x = 3; var old = x--; var current = --x; old * 10 + current;",
			expected: "31",
		},
		{
			name:     "parenthesized variable target",
			source:   "var x = 4; (++x) + (x++);",
			expected: "10",
		},
		{
			name:     "numeric string coercion",
			source:   `var x = "4"; ++x; x;`,
			expected: "NaN",
		},
		{
			name:     "boolean coercion",
			source:   "var x = true; ++x; x;",
			expected: "2",
		},
		{
			name:     "local variable",
			source:   "fun update() { var x = 2; var old = x++; return old * 10 + x; } update();",
			expected: "23",
		},
		{
			name:     "float value",
			source:   "var x = 1.5; var old = x++; old * 10 + x;",
			expected: "17.5",
		},
		{
			name:     "big integer",
			source:   "var x = 1n; var old = x++; old * 10 + x;",
			expected: "12",
		},
		{
			name:     "postfix precedence",
			source:   "var x = 1; var result = x++ + x; result * 10 + x;",
			expected: "32",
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

func TestIncrementAndDecrementOnPropertiesAndIndexes(t *testing.T) {
	source := `
		class Counter {}
		var counter = Counter();
		counter.value = 2;
		var oldProperty = counter.value++;
		var newProperty = ++counter.value;
		var values = [3];
		var oldIndex = values[0]--;
		var newIndex = ++values[0];
		var dict = {"key": 5};
		var oldDictValue = dict["key"]++;
		var buffer = Buffer(8);
		var oldBufferValue = buffer[0]--;
		oldProperty == 2 and counter.value == 4 and
			newProperty == 4 and oldIndex == 3 and values[0] == 3 and
			newIndex == 3 and oldDictValue == 5 and dict["key"] == 6 and
			oldBufferValue == 8 and buffer[0] == 7;
	`
	if got := fmt.Sprint(runSource(t, source)); got != "true" {
		t.Fatalf("got %s, want true", got)
	}
}

func TestIncrementPropertyReceiverEvaluatedOnce(t *testing.T) {
	source := `
		class Counter {}
		var counter = Counter();
		counter.value = 5;
		var calls = 0;
		fun receiver() {
			calls += 1;
			return counter;
		}
		var old = receiver().value++;
		calls == 1 and old == 5 and counter.value == 6;
	`
	if got := fmt.Sprint(runSource(t, source)); got != "true" {
		t.Fatalf("got %s, want true", got)
	}
}

func TestIncrementAndDecrementTargetEvaluatedOnceInOrder(t *testing.T) {
	source := `
		var order = 0;
		fun makeList() {
			order = order * 10 + 1;
			return [7];
		}
		fun getIndex() {
			order = order * 10 + 2;
			return 0;
		}
		var old = makeList()[getIndex()]++;
		order * 10 + old;
	`
	if got := fmt.Sprint(runSource(t, source)); got != "127" {
		t.Fatalf("got %s, want 127", got)
	}
}
