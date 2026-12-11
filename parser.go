package main

type Parser struct {
	lexer     *Lexer
	curToken  Token
	peekToken Token
	errors    []string
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{
		lexer:  l,
		errors: []string{},
	}

	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func (p *Parser) curTokenIs(t TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}

	p.errors = append(p.errors, "unexpected token")
	return false
}

func (p *Parser) parseExpression() Expr {
	if p.curTokenIs(Lambda) {
		return p.parseAbstraction()
	}

	return p.parseApplication()
}

func (p *Parser) parseAbstraction() Expr {
	if !p.expectPeek(Ident) {
		return nil
	}

	param := p.curToken.Literal

	if !p.expectPeek(Dot) {
		return nil
	}

	p.nextToken()

	body := p.parseExpression()
	if body == nil {
		return nil
	}

	return Abstraction{
		Param: param,
		Body:  body,
	}
}

func (p *Parser) parseApplication() Expr {
	left := p.parseAtom()

	if left == nil {
		return nil
	}

	for p.peekTokenIs(Ident) || p.peekTokenIs(Lparen) {
		p.nextToken()

		right := p.parseAtom()
		if right == nil {
			return nil
		}

		left = Application{
			Left:  left,
			Right: right,
		}
	}

	return left
}

func (p *Parser) parseAtom() Expr {
	switch p.curToken.Type {
	case Ident:
		return Variable{
			Name: p.curToken.Literal,
		}

	case Lparen:
		p.nextToken()

		expr := p.parseExpression()
		if expr == nil {
			return nil
		}

		if !p.expectPeek(Rparen) {
			return nil
		}

		return expr
	}

	return nil
}

func (p *Parser) Errors() []string {
	return p.errors
}
