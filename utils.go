package main

import "fmt"

type Expr interface {
	exprNode()
}

type Variable struct {
	Name string
}

type Abstraction struct {
	Param string
	Body  Expr
}

type Application struct {
	Left  Expr
	Right Expr
}

func (Variable) exprNode()    {}
func (Abstraction) exprNode() {}
func (Application) exprNode() {}

func ExprToString(expr Expr) string {
	switch e := expr.(type) {
	case Variable:
		return e.Name

	case Abstraction:
		return "λ" + e.Param + "." + ExprToString(e.Body)

	case Application:
		return "(" + ExprToString(e.Left) + ") (" + ExprToString(e.Right) + ")"
	}

	return ""
}

type TokenType int

const (
	Lambda TokenType = iota
	Dot
	Lparen
	Rparen
	Ident
	Eof
	Illegal
)

type Token struct {
	Type    TokenType
	Literal string
}

var freshCounter int

func FreshVariable(avoid map[string]struct{}) string {
	for {
		name := fmt.Sprintf("v%d", freshCounter)
		freshCounter++

		if _, exists := avoid[name]; !exists {
			return name
		}
	}
}
