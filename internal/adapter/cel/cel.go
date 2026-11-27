// Package cel answers a decision graph's expressions with CEL (the Common
// Expression Language, cel.dev/cel-go). The facts an expression
// reads come from events and are data: they are bound as read-only values
// and never parsed. Each expression is type-checked when it is compiled,
// and bounded in work and in time when it is evaluated.
package cel

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	celgo "cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// The bounds of an expression.
const (
	// MaxLength is the most characters an expression may have.
	MaxLength = 1024
	// CostLimit is the most work one evaluation may do, in CEL's units of
	// cost.
	CostLimit = 100_000
	// Timeout is the longest one evaluation may take.
	Timeout = 100 * time.Millisecond
	// interruptEvery is how many iterations of a comprehension run between
	// two checks of the context.
	interruptEvery = 64
)

// Engine is the CEL port.ExpressionEngine. It is safe for concurrent use.
type Engine struct {
	env     *celgo.Env
	timeout time.Duration
}

var _ port.ExpressionEngine = (*Engine)(nil)

// New returns an Engine whose expressions see the variables of facts.go,
// the standard functions, and of the macros only has, all, exists and
// exists_one: none that builds a new list.
func New() (*Engine, error) {
	opts := []celgo.EnvOption{
		celgo.ClearMacros(),
		celgo.Macros(celgo.HasMacro, celgo.AllMacro, celgo.ExistsMacro, celgo.ExistsOneMacro),
		celgo.CrossTypeNumericComparisons(true),
		celgo.ParserExpressionSizeLimit(MaxLength),
	}
	opts = append(opts, declarations()...)
	env, err := celgo.NewEnv(opts...)
	if err != nil {
		return nil, fmt.Errorf("cel environment: %w", err)
	}
	return &Engine{env: env, timeout: Timeout}, nil
}

// Compile implements port.ExpressionEngine.
func (e *Engine) Compile(expr string) (port.Predicate, error) {
	if n := utf8.RuneCountInString(expr); n > MaxLength {
		return nil, fmt.Errorf("the expression is %d characters, more than %d: %w", n, MaxLength, errs.ErrInvalid)
	}
	ast, iss := e.env.Compile(expr)
	if err := iss.Err(); err != nil {
		return nil, fmt.Errorf("the expression does not compile: %v: %w", err, errs.ErrInvalid)
	}
	if out := ast.OutputType(); !out.IsExactType(types.BoolType) && !out.IsExactType(types.DynType) {
		return nil, fmt.Errorf("the expression answers a %s; it must answer yes or no: %w", out, errs.ErrInvalid)
	}
	prg, err := e.env.Program(ast,
		celgo.CostLimit(CostLimit),
		celgo.InterruptCheckFrequency(interruptEvery),
		celgo.EvalOptions(celgo.OptOptimize),
	)
	if err != nil {
		return nil, fmt.Errorf("the expression cannot run: %v: %w", err, errs.ErrInvalid)
	}
	return predicate{prg: prg, timeout: e.timeout, inputs: storedInputs(ast.NativeRep())}, nil
}

type predicate struct {
	prg     celgo.Program
	timeout time.Duration
	inputs  port.PredicateInputs
}

func (p predicate) Inputs() port.PredicateInputs { return p.inputs }

// Eval implements port.Predicate. An evaluation cut by ctx, or by Timeout,
// returns the context's error; any other failure, a cost overrun and a fact
// over the bounds of facts.go included, is errs.ErrInvalid.
func (p predicate) Eval(ctx context.Context, f decision.Facts) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	vars, err := activation(f)
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	out, _, err := p.prg.ContextEval(ctx, vars)
	if err != nil {
		if cerr := ctx.Err(); cerr != nil {
			return false, fmt.Errorf("the expression was cut short: %w", cerr)
		}
		return false, fmt.Errorf("the expression failed: %v: %w", err, errs.ErrInvalid)
	}
	b, ok := out.(types.Bool)
	if !ok {
		return false, fmt.Errorf("the expression answered a %s, not yes or no: %w", out.Type(), errs.ErrInvalid)
	}
	return bool(b), nil
}
