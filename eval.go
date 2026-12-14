package main

func Subsitute(exp Expr, vari Variable, replacement Expr) Expr {
	switch e := exp.(type) {
	case Variable:
		if e.Name == vari.Name {
			return replacement
		}

	case Application:
		return Application{
			Left:  Subsitute(e.Left, vari, replacement),
			Right: Subsitute(e.Right, vari, replacement),
		}

	case Abstraction:
		if e.Param == vari.Name {
			return e
		}

		return Abstraction{
			Param: e.Param,
			Body:  Subsitute(e.Body, vari, replacement),
		}
	}

	return nil
}

func Reduce(expr Expr) (Expr, bool) {
	switch e := expr.(type) {
	case Variable:
		return e, false

	case Abstraction:
		body, reduced := Reduce(e.Body)

		if !reduced {
			return e, false
		}

		return Abstraction{
			Param: e.Param,
			Body:  body,
		}, true

	case Application:
		if abs, ok := e.Left.(Abstraction); ok {
			return Subsitute(abs.Body, Variable{Name: abs.Param}, e.Right), true
		}

		left, reduced := Reduce(e.Left)

		if reduced {
			return Application{
				Left:  left,
				Right: e.Right,
			}, true
		}

		right, reduced := Reduce(e.Right)

		if reduced {
			return Application{
				Left:  e.Left,
				Right: right,
			}, true
		}

		return e, false
	}

	return nil, false
}

func Eval(exp Expr) Expr {
	expr, ok := Reduce(exp)

	for !ok {
		expr, ok = Reduce(expr)
	}

	return expr
}
