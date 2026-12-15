package main

func Subsitute(exp Expr, vari Variable, replacement Expr) Expr {
	switch e := exp.(type) {
	case Variable:
		if e.Name == vari.Name {
			return replacement
		}
		return e

	case Application:
		return Application{
			Left:  Subsitute(e.Left, vari, replacement),
			Right: Subsitute(e.Right, vari, replacement),
		}

	case Abstraction:
		if e.Param == vari.Name {
			return e
		}

		freeVars := EvalFreeVariables(replacement)

		if _, exists := freeVars[e.Param]; exists {
			avoid := EvalFreeVariables(e.Body)

			for name := range EvalFreeVariables(replacement) {
				avoid[name] = struct{}{}
			}

			avoid[vari.Name] = struct{}{}
			avoid[e.Param] = struct{}{}

			newName := FreshVariable(avoid)

			renamed := AlphaConversion(e, e.Param, newName)
			e = renamed.(Abstraction)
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
	expr := exp

	for {
		next, reduced := Reduce(expr)

		if !reduced {
			return expr
		}

		expr = next
	}
}

func EvalFreeVariables(expr Expr) map[string]struct{} {
	set := map[string]struct{}{}

	switch e := expr.(type) {
	case Variable:
		set[e.Name] = struct{}{}

	case Application:
		left := EvalFreeVariables(e.Left)
		right := EvalFreeVariables(e.Right)

		for name := range left {
			set[name] = struct{}{}
		}

		for name := range right {
			set[name] = struct{}{}
		}

	case Abstraction:
		set = EvalFreeVariables(e.Body)
		delete(set, e.Param)
	}

	return set
}

func RenameBoundOccurrences(expr Expr, oldName string, newName string) Expr {
	switch e := expr.(type) {
	case Variable:
		if e.Name == oldName {
			return Variable{Name: newName}
		}
		return e

	case Application:
		return Application{
			Left:  RenameBoundOccurrences(e.Left, oldName, newName),
			Right: RenameBoundOccurrences(e.Right, oldName, newName),
		}

	case Abstraction:
		if e.Param == oldName {
			return e
		}

		return Abstraction{
			Param: e.Param,
			Body:  RenameBoundOccurrences(e.Body, oldName, newName),
		}
	}

	return nil
}

func AlphaConversion(expr Expr, oldName string, newName string) Expr {
	abs, ok := expr.(Abstraction)

	if !ok || abs.Param != oldName {
		return expr
	}

	return Abstraction{
		Param: newName,
		Body:  RenameBoundOccurrences(abs.Body, oldName, newName),
	}
}

func Resolve(expr Expr, assignments map[string]string) Expr {
	return resolveExpr(expr, assignments, map[string]struct{}{}, map[string]struct{}{})
}

func resolveExpr(expr Expr, assignments map[string]string, bound map[string]struct{}, resolving map[string]struct{}) Expr {
	switch e := expr.(type) {
	case Variable:
		if _, isBound := bound[e.Name]; isBound {
			return e
		}

		val, ok := assignments[e.Name]
		if !ok {
			return e
		}

		if _, inProgress := resolving[e.Name]; inProgress {
			return e
		}

		lexer := NewLexer(val)
		parser := NewParser(lexer)
		parsed := parser.parseExpression()
		if parsed == nil || len(parser.Errors()) > 0 {
			return e
		}

		newResolving := map[string]struct{}{}
		for k, v := range resolving {
			newResolving[k] = v
		}
		newResolving[e.Name] = struct{}{}

		return resolveExpr(parsed, assignments, map[string]struct{}{}, newResolving)

	case Application:
		return Application{
			Left:  resolveExpr(e.Left, assignments, bound, resolving),
			Right: resolveExpr(e.Right, assignments, bound, resolving),
		}

	case Abstraction:
		newBound := map[string]struct{}{}
		for k, v := range bound {
			newBound[k] = v
		}
		newBound[e.Param] = struct{}{}

		return Abstraction{
			Param: e.Param,
			Body:  resolveExpr(e.Body, assignments, newBound, resolving),
		}
	}

	return expr
}
