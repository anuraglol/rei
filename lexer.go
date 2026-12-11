package main

type Lexer struct {
	input        string
	position     int
	readPosition int
	ch           byte
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}

	l.position = l.readPosition
	l.readPosition++
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) readIdentifier() string {
	position := l.position

	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}

	return l.input[position:l.position]
}

func isLetter(ch byte) bool {
	return ch >= 'a' && ch <= 'z' ||
		ch >= 'A' && ch <= 'Z' ||
		ch == '_'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	var tok Token

	switch l.ch {
	case '\\':
		tok = Token{Type: Lambda, Literal: string(l.ch)}
	case '.':
		tok = Token{Type: Dot, Literal: string(l.ch)}
	case '(':
		tok = Token{Type: Lparen, Literal: string(l.ch)}
	case ')':
		tok = Token{Type: Rparen, Literal: string(l.ch)}
	case 0:
		tok = Token{Type: Eof, Literal: ""}
	default:
		if isLetter(l.ch) {
			tok = Token{
				Type:    Ident,
				Literal: l.readIdentifier(),
			}
			return tok
		}

		tok = Token{Type: Illegal, Literal: string(l.ch)}
	}

	l.readChar()
	return tok
}
