package token

import "fmt"

type TokenType int

const (
	//Bracket operators
	LEFT_PAREN TokenType = iota
	RIGHT_PAREN
	LEFT_BRACE
	RIGHT_BRACE
	LEFT_BRACKET
	RIGHT_BRACKET

	//Operators
	AMPERSAND
	ARROW
	CARET
	COLON
	COMMA
	DOT
	DOUBLE_GREATER
	DOUBLE_LESS
	DOUBLE_STAR
	ELLIPSIS
	HALF_ELLIPSIS
	HALF_ELLIPSIS_EQUALS
	MINUS
	MINUS_MINUS
	PERCENT
	PIPE
	PLUS
	PLUS_PLUS
	QUESTION
	SEMICOLON
	SLASH
	STAR
	TILDE

	//Comparison operators
	BANG
	BANG_EQUAL
	EQUAL
	EQUAL_EQUAL
	GREATER
	GREATER_EQUAL
	LESS
	LESS_EQUAL

	//Names, strings, and numbers
	IDENTIFIER
	STRING
	NUMBER
	BIG_NUMBER

	//Reserved keywords
	AND
	ASSERT
	BREAK
	CASE
	CATCH
	CLASS
	CONTINUE
	DEFAULT
	DO
	ELSE
	ENUM
	FALSE
	FINALLY
	FOR
	FOREACH
	FUN
	IF
	IMPORT
	INCLUDE
	INFINITY
	LOOP
	NAN
	NIL
	OR
	PRINT
	PRINTERR
	PUT
	PUTERR
	REPEAT
	RETURN
	STATIC
	SUPER
	SWITCH
	THIS
	THROW
	TRUE
	TRY
	VAR
	WHILE

	//Compound assignment operators
	AMPERSAND_EQUAL
	AND_EQUAL
	CARET_EQUAL
	DOUBLE_GREATER_EQUAL
	DOUBLE_LESS_EQUAL
	DOUBLE_STAR_EQUAL
	MINUS_EQUAL
	OR_EQUAL
	PERCENT_EQUAL
	PIPE_EQUAL
	PLUS_EQUAL
	SLASH_EQUAL
	STAR_EQUAL

	//EOF token
	EOF
)

var tokenArr = [...]string{
	//Bracket operators
	"LEFT_PAREN",
	"RIGHT_PAREN",
	"LEFT_BRACE",
	"RIGHT_BRACE",
	"LEFT_BRACKET",
	"RIGHT_BRACKET",

	//Operators
	"AMPERSAND",
	"ARROW",
	"CARET",
	"COLON",
	"COMMA",
	"DOT",
	"DOUBLE_GREATER",
	"DOUBLE_LESS",
	"DOUBLE_STAR",
	"ELLIPSIS",
	"HALF_ELLIPSIS",
	"HALF_ELLIPSIS_EQUALS",
	"MINUS",
	"MINUS_MINUS",
	"PERCENT",
	"PIPE",
	"PLUS",
	"PLUS_PLUS",
	"QUESTION",
	"SEMICOLON",
	"SLASH",
	"STAR",
	"TILDE",

	//Comparison operators
	"BANG",
	"BANG_EQUAL",
	"EQUAL",
	"EQUAL_EQUAL",
	"GREATER",
	"GREATER_EQUAL",
	"LESS",
	"LESS_EQUAL",

	//Names, strings, and numbers
	"IDENTIFIER",
	"STRING",
	"NUMBER",
	"BIG_NUMBER",

	//Reserved keywords
	"AND",
	"ASSERT",
	"BREAK",
	"CASE",
	"CATCH",
	"CLASS",
	"CONTINUE",
	"DEFAULT",
	"DO",
	"ELSE",
	"ENUM",
	"FALSE",
	"FINALLY",
	"FOR",
	"FOREACH",
	"FUN",
	"IF",
	"IMPORT",
	"INCLUDE",
	"INFINITY",
	"LOOP",
	"NAN",
	"NIL",
	"OR",
	"PRINT",
	"PRINTERR",
	"PUT",
	"PUTERR",
	"REPEAT",
	"RETURN",
	"STATIC",
	"SUPER",
	"SWITCH",
	"THIS",
	"THROW",
	"TRUE",
	"TRY",
	"VAR",
	"WHILE",

	//Compound assignment operators
	"AMPERSAND_EQUAL",
	"AND_EQUAL",
	"CARET_EQUAL",
	"DOUBLE_GREATER_EQUAL",
	"DOUBLE_LESS_EQUAL",
	"DOUBLE_STAR_EQUAL",
	"MINUS_EQUAL",
	"OR_EQUAL",
	"PERCENT_EQUAL",
	"PIPE_EQUAL",
	"PLUS_EQUAL",
	"SLASH_EQUAL",
	"STAR_EQUAL",

	//EOF token
	"EOF",
}

type Token struct {
	TokenType
	Lexeme  string
	Literal any
	Line    int
	Quote   byte
}

func NewToken(tokenType TokenType, lexeme string, literal any, line int, quote byte) *Token {
	return &Token{
		TokenType: tokenType,
		Lexeme:    lexeme,
		Literal:   literal,
		Line:      line,
		Quote:     quote,
	}
}

func (t *Token) String() string {
	return fmt.Sprintf("Token [TokenType=%v, Lexeme=%v, Literal=%v, Line=%v, Quote=%c]",
		tokenArr[t.TokenType], t.Lexeme, t.Literal, t.Line, t.Quote)
}
