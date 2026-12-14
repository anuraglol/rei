# Rei Lambda Interpreter Roadmap

Rei is a small Go lambda calculus interpreter. The current implementation has an AST, byte-based lexer, recursive-descent parser, and string printer; reduction is not implemented yet.

## Current state

- **AST:** `Variable`, `Abstraction`, `Application`
- **Syntax:** `\\x. x`, parentheses, and left-associative application
- **Lexer:** skips whitespace and recognizes lambda (`\\`), dot, parentheses, identifiers, EOF, and illegal bytes
- **Parser:** parses abstractions and applications recursively
- **Missing:** beta reduction, capture-avoiding substitution, free-variable analysis, evaluation loop, REPL/error positions, tests

### Immediate correctness gaps

1. `parseApplication` only continues across identifiers and `(`; it cannot parse an abstraction as the right side of an application in all contexts.
2. `parseAtom` leaves the parser at closing `)`; `parseExpression` is also partly responsible for advancement. This deserves a clean Pratt-style/grammar refactor.
3. The lexer is byte-oriented, so Unicode identifiers and the actual `λ` character are not supported.
4. No source locations or useful syntax-error text exist.
5. `main` parses and prints but never reduces.

## Recommended milestones

### Phase 1 — Make the core interpreter correct

**Goal:** produce, preserve, and reduce valid ASTs with no variable-capture bugs.

1. Add AST/source structure tests before implementation.
2. Define precise grammar:
   - `expr := abstraction | application`
   - `abstraction := "\\" ident "." expr`
   - `application := atom atom*`
   - `atom := ident | "(" expr ")"`
   - application is left-associative; abstractions extend as far right as possible
3. Fix parser boundary logic and add parser methods for isolated expressions.
4. Add source positions (offset/line/column) to tokens and parser diagnostics.
5. Implement `FreeVariables(expr)`, then capture-avoiding `Substitute(expr, name, replacement)`.
6. Implement beta reduction:
   - variable: unchanged
   - abstraction: reduce according to strategy
   - application: perform beta step when left is an abstraction
7. Add a reduction-step counter and a maximum-step limit to detect divergent terms.

**Suggested next implementation:** `Reducer.Step`, `Reducer.Reduce`, and `Substitute` with a `FreeVariables` set. Represent this as pure functions initially to simplify testing.

### Phase 2 — Reduction strategies

**Goal:** make evaluation behavior explicit and selectable.

- **Call-by-name:** reduce the outermost redex and do not reduce inside arguments.
- **Call-by-need:** call-by-name plus memoized/shared arguments (requires graph or stateful representation).
- **Call-by-value:** evaluate the right side and left side before beta substitution; only abstractions are values.
- **Normal-order:** repeatedly reduce the leftmost outermost redex.
- **Applicative-order:** repeatedly reduce arguments then the leftmost innermost redex.

Start with normal-order and/or call-by-name. Expose the strategy in the CLI and keep strategy logic separate from substitution and AST types.

Useful evaluation cases:

- `(\\x. x) y -> y`
- `(\\x. \\y. x) a b -> a`
- `(\\x. x x) (\\y. y) -> (\\y. y) (\\y. y)`
- capture case: `\\y. (\\x. \\y. x) y` must not capture `y`
- omega: `(\\x. x x) (\\x. x x)` must stop safely at the configured limit

### Phase 3 — Usable CLI and REPL

- Accept expressions through arguments and stdin.
- Add `:steps`, `:strategy`, `:help`, `:quit`, and `:reset` REPL commands.
- Print each reduction step or only the final normal form, with an `--steps` flag.
- Support names such as `\\lambda?` and Unicode `λ` syntax.
- Add clean parse and evaluation errors with source spans.
- Replace `panic` in `main` with a normal exit status and diagnostic.

Example: `rei --strategy normal "(\\x. x) (\\y. y)"`

### Phase 4 — Core language features

Choose features deliberately; names and arithmetic are extensions, not pure lambda calculus.

- Multiple parameters and named abstractions (`\\x y. body`)
- Let/letrec bindings: `let id = \\x. x in id z`
- Named top-level definitions and a `prelude`
- Church encodings for booleans, numerals, pairs, lists, recursion
- Syntax sugar for function application and grouping
- Fixpoint combinators once recursion is tested
- Optional primitive literals and operations only after the pure kernel is stable

For named recursion, prefer syntax and a small environment or an explicit fixpoint rather than mutating AST nodes.

## Testing strategy

Create a table-driven test suite covering:

- lexer tokens and whitespace
- parser AST shape and associativity
- parser recovery and malformed expressions
- free variables
- substitution/capture avoidance
- beta reduction for all core cases
- alpha equivalence
- strategy behavior
- normal forms and nontermination limits
- Unicode and source diagnostics once supported

Conventional Go layout:

- `lexer_test.go`
- `parser_test.go`
- `reducer_test.go`
- `ast_test.go`
- `integration_test.go`

Run and maintain:

- `go test ./...`
- `go vet ./...`
- `go test -race ./...`
- benchmarks for deep terms and long substitutions

## Technical design decisions

### AST ownership

Use value types only while the project is small. If reduction or sharing becomes complicated, switch to pointers but keep constructors and one AST convention consistent. Avoid mixing pointer and value cases in type switches.

### Names and shadowing

The first implementation should keep string names and implement correct substitution. This is easiest to teach but is fragile for generated variable names. Fresh names should be deterministic and avoid both bound and free names.

A strong later upgrade is de Bruijn indices:

- variables are indices: `λ. λ. 1 0`
- alpha-equivalent terms have identical representations
- capture avoidance becomes index shifting/shifting-aware substitution
- pretty-printing requires generated names plus a name environment

Implement named terms first, test thoroughly, then add a de Bruijn-only internal representation or a bidirectional conversion for the next correctness milestone.

### Position and diagnostics

Keep spans in the lexer/parser rather than deriving them later. A token should include offset and length; a program diagnostic can then render `line:column: message`.

### Identity and printing

Make `String` total and side-effect-free. It should preserve enough parentheses for unambiguous round-tripping. Introduce `Pretty(expr)` separately later if it differs from canonical `String`.

### Equivalence

Implement alpha equivalence after named reduction is stable:
- rename bound variables consistently
- compare application structure left-to-right
- or add de Bruijn conversion and compare indices

## Suggested implementation order

1. Add parser/reducer tests and fix AST/parser boundaries.
2. Implement free variables and substitution.
3. Implement one-step and bounded normal-order reduction.
4. Improve diagnostics and CLI input.
5. Add call-by-value and a strategy interface.
6. Add REPL commands and pretty printing.
7. Add bindings/prelude features or de Bruijn internal terms.
8. Add performance benchmarks and optional optimization.

## Definition of done for the first release

- All core terms parse with clear left associativity and scope rules.
- Beta reduction is capture-free.
- Normal, beta, and alpha behavior have tests.
- Omega/recuring terms stop through a visible step limit.
- CLI accepts arguments/stdin and reports errors cleanly.
- `go test ./...`, `go vet ./...`, and race tests pass.
- The README documents syntax, commands, evaluation strategy, and examples.

## Stretch directions

- Typed lambda calculus (simple types, System F)
- Type inference and Hindley--Milner
- WASM or web playground
- Source maps and AST visualization
- Call tracer/proof-of-reduction output
- Package/module system
- Parallel or partial evaluator
