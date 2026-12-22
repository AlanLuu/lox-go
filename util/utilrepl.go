package util

type ReplInputState struct {
	Depth          int
	Incomplete     bool
	Mismatched     bool
	UnclosedString bool
}

// AnalyzeReplInput reports whether REPL input needs another line and tracks
// open delimiter depth. Strings and comments are excluded from delimiter
// matching, and mismatched closing delimiters are reported explicitly.
func AnalyzeReplInput(s string) ReplInputState {
	runes := []rune(s)
	stack := make([]rune, 0)
	var quote rune
	escaped := false
	inBlockComment := false
	inLineComment := false

	matching := func(open, close rune) bool {
		return (open == '(' && close == ')') ||
			(open == '{' && close == '}') ||
			(open == '[' && close == ']')
	}

	mismatched := false
	for i := 0; i < len(runes); i++ {
		current := runes[i]
		if inLineComment {
			if current == '\n' {
				inLineComment = false
			}
			continue
		}
		if inBlockComment {
			if current == '*' && i+1 < len(runes) && runes[i+1] == '/' {
				inBlockComment = false
				i++ // consume the closing '/'
			}
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
			} else if current == '\\' {
				escaped = true
			} else if current == quote {
				quote = 0
			}
			continue
		}
		if current == '"' || current == '\'' {
			quote = current
			continue
		}
		if current == '/' && i+1 < len(runes) {
			if runes[i+1] == '/' {
				inLineComment = true
				continue
			}
			if runes[i+1] == '*' {
				inBlockComment = true
				i++ // consume the opening '*'
				continue
			}
		}
		switch current {
		case '(', '{', '[':
			stack = append(stack, current)
		case ')', '}', ']':
			if len(stack) == 0 || !matching(stack[len(stack)-1], current) {
				mismatched = true
			} else {
				stack = stack[:len(stack)-1]
			}
		}
	}

	depth := len(stack)
	if mismatched {
		depth = 0
	}
	return ReplInputState{
		Depth:          depth,
		Incomplete:     !mismatched && (quote != 0 || inBlockComment || len(stack) > 0),
		Mismatched:     mismatched,
		UnclosedString: !mismatched && quote != 0,
	}
}

// Unused for now, but could be useful in the future for REPL input analysis.
func CountBraces(s string) (int, int) {
	leftBraceCount := 0
	rightBraceCount := 0
	runes := []rune(s)
	var quote rune
	escaped := false
	inBlockComment := false
	inLineComment := false
	for i, current := range runes {
		if inLineComment {
			if current == '\n' {
				inLineComment = false
			}
			continue
		}
		if inBlockComment {
			if current == '*' && i+1 < len(runes) && runes[i+1] == '/' {
				inBlockComment = false
			}
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
			} else if current == '\\' {
				escaped = true
			} else if current == quote {
				quote = 0
			}
			continue
		}
		if current == '"' || current == '\'' {
			quote = current
			continue
		}
		if current == '/' && i+1 < len(runes) {
			if runes[i+1] == '/' {
				inLineComment = true
				continue
			}
			if runes[i+1] == '*' {
				inBlockComment = true
				continue
			}
		}
		switch current {
		case '{':
			leftBraceCount++
		case '}':
			rightBraceCount++
		}
	}
	return leftBraceCount, rightBraceCount
}
