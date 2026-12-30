package liquid

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/osteele/liquid/expressions"
	"github.com/osteele/liquid/filters"
	"github.com/osteele/liquid/render"
	"github.com/osteele/liquid/values"
)

// The work one render may do (ADR 0174). A template is written by a Workspace Member or an API
// client and rendered in the process every Workspace shares, once per recipient, so what it may
// build and how long it may loop is bounded by the render, as Shopify's Liquid bounds it by a render
// score. The bounds are counts, not a clock, so a render ends the same way every time.
const (
	// MaxSteps is how many loop iterations, assigns and captures a render may run, whether the loop
	// body writes anything or not.
	MaxSteps = 5000
	// MaxValueBytes is the text one value may hold: an assign, a capture or a filter's result, a
	// string or the strings of an array together.
	MaxValueBytes = 256 << 10
	// MaxItems is how many items one array may hold: an assign, a filter's input or result, a range.
	MaxItems = 1000
	// MaxOutputBytes is how much a render may write.
	MaxOutputBytes = 1 << 20
	// MaxWorkBytes is how much a render may read again: the source of a loop's body on each pass, and
	// what each filter takes and gives. It bounds what the steps leave out, a long body or a long
	// chain of filters that writes nothing.
	MaxWorkBytes = 16 << 20
	// MaxTagBytes is how long one tag or output may be. A scan for the end of a tag gives up past it
	// (End), so a text of tags never closed is read once, not once per tag.
	MaxTagBytes = 8 << 10
	// MaxOpenBytes is how far a template's tags and outputs may be from what closes them, all together
	// (checkOpen).
	MaxOpenBytes = 1 << 20
	// itemWork is what an item of an array or a map counts as in MaxWorkBytes: a filter compares or
	// converts it, whatever text it holds.
	itemWork = 32
)

// ErrTooMuchWork is a render that goes past a bound above: the template's own failure, the same on
// every attempt, so a send never retries it.
var ErrTooMuchWork = errors.New("the template does more work than a render may")

// budget is one render's count of steps and of the bytes it read again, carried in its bindings
// under budgetKey and held by its filters and its numbers.
type budget struct {
	steps, work int
	// computing is whether the render reads its numbers as their float64 (number).
	computing bool
}

// spend counts n bytes as read again by the render.
func (b *budget) spend(n int) error {
	b.work += n
	if b.work > MaxWorkBytes {
		return fmt.Errorf("%w: its loops and filters read more than %d bytes", ErrTooMuchWork, MaxWorkBytes)
	}
	return nil
}

// budgetKey is the binding the budget rides in: no template can name it, since a Liquid name never
// holds a NUL.
const budgetKey = "\x00budget"

// charge spends one step of the render's budget, and the source bytes the step renders again.
func charge(ctx render.Context, source int) error {
	b, ok := ctx.Get(budgetKey).(*budget)
	if !ok {
		return nil
	}
	b.steps++
	if b.steps > MaxSteps {
		return fmt.Errorf("%w: more than %d loop iterations, assigns and captures", ErrTooMuchWork, MaxSteps)
	}
	return b.spend(source)
}

// boundedEngine is a Liquid engine whose renders are bounded: osteele/liquid's own parser and renderer, with
// the loops, assign and capture counted and every filter's input and result measured.
type boundedEngine struct {
	cfg render.Config
	// renders holds the renders that ended, for the next ones: the library hands a filter no
	// context, so the filters are registered per render, around its budget.
	renders sync.Pool
}

// boundedRender is what one render has to itself: its budget and the configuration whose filters
// spend it.
type boundedRender struct {
	budget budget
	cfg    render.Config
}

// newEngine is an engine with no file tags that escapes each value it writes with escaper, or writes
// it as it is when escaper is nil.
func newEngine(escaper render.Replacer) *boundedEngine {
	cfg := render.NewConfig()
	cfg.TemplateStore = noFiles{}
	addTags(&cfg)
	return &boundedEngine{cfg: cfg, renders: sync.Pool{New: func() any {
		r := &boundedRender{cfg: cfg}
		// The copy of cfg shares its map of filters, so the render starts one of its own.
		r.cfg.Config.Config = expressions.NewConfig()
		guardFilters(&r.cfg, &r.budget)
		if escaper != nil {
			r.cfg.SetAutoEscapeReplacer(escaper)
		}
		return r
	}}}
}

// ErrUnparsable is a template the library panicked on rather than refused: a syntax it did not
// expect, such as an identifier of characters it cannot read.
var ErrUnparsable = errors.New("the template cannot be read")

// render renders source with bindings, within the bounds above: its compiled tree (compiled) and a
// budget of its own. A panic of the library is the template's failure, never the process's.
func (e *boundedEngine) render(source string, bindings map[string]any) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = "", fmt.Errorf("%w: %v", ErrUnparsable, r)
		}
	}()
	root, err := e.compiled(source)
	if err != nil {
		return "", err
	}
	own, ok := e.renders.Get().(*boundedRender)
	if !ok {
		return "", errors.New("the pool of renders holds something else")
	}
	defer e.renders.Put(own)
	own.budget = budget{}
	vars := make(map[string]any, len(bindings)+1)
	for name, value := range bindings {
		vars[name], _ = own.budget.bind(value)
	}
	vars[budgetKey] = &own.budget
	var b strings.Builder
	if rerr := render.Render(root, &cappedWriter{w: &b, limit: MaxOutputBytes, what: "a render writes"}, vars, own.cfg); rerr != nil {
		if overBudget(rerr) {
			return "", tooMuchWorkError{rerr}
		}
		return "", withoutValue(rerr)
	}
	return b.String(), nil
}

// withoutValue is err without the value it quotes: a filter or a conversion names the value it could
// not take, which is the recipient's, and the error is kept past them. The filter and the place in the
// template stay, and so do the words of a filter that name no value: a wrong number of arguments and a
// division by zero.
func withoutValue(err error) error {
	if fe, ok := errors.AsType[expressions.FilterError](err); ok {
		if _, parity := errors.AsType[*values.CallParityError](fe.Err); parity || strings.HasSuffix(fe.Err.Error(), "division by zero") {
			return err
		}
		return errors.New(strings.Replace(err.Error(), fe.Error(), fmt.Sprintf("filter %q cannot take a value it is given", fe.FilterName), 1))
	}
	if te, ok := errors.AsType[values.TypeError](err); ok {
		return errors.New(strings.Replace(err.Error(), te.Error(), "a value is not of the type it is used as", 1))
	}
	return err
}

// tooMuchWorkError is a render error a bound caused, kept as the library worded it (with the place
// in the template) and matching ErrTooMuchWork.
type tooMuchWorkError struct{ error }

func (t tooMuchWorkError) Unwrap() []error { return []error{t.error, ErrTooMuchWork} }

// overBudget reports whether err comes from a bound: the library carries a tag's error as its Cause
// and a filter's in a FilterError, neither of which unwraps.
func overBudget(err error) bool {
	for err != nil {
		if errors.Is(err, ErrTooMuchWork) {
			return true
		}
		if fe, ok := errors.AsType[expressions.FilterError](err); ok {
			err = fe.Err
			continue
		}
		c, ok := err.(interface{ Cause() error })
		if !ok || errors.Is(c.Cause(), err) {
			return false
		}
		err = c.Cause()
	}
	return false
}

// cappedWriter refuses a write past limit, and names what is written.
type cappedWriter struct {
	w       io.Writer
	limit   int
	what    string
	written int
}

func (c *cappedWriter) Write(p []byte) (int, error) {
	if c.written+len(p) > c.limit {
		return 0, fmt.Errorf("%w: %s at most %d bytes", ErrTooMuchWork, c.what, c.limit)
	}
	n, err := c.w.Write(p)
	c.written += n
	return n, err
}

var (
	// stringPattern is a string literal as the library's lexer reads one: a double-quoted one has
	// backslash escapes, a single-quoted one has none.
	stringPattern = regexp.MustCompile(`(?s)"(?:[^"\\]|\\.)*"|'[^']*'`)
	// rangePattern is a Liquid range of two written numbers, (from..to), in a tag or an output.
	rangePattern = regexp.MustCompile(`\(\s*(-?\d+)\s*\.\.\s*(-?\d+)\s*\)`)
)

// checkOpen refuses a template that leaves many tags or outputs open. The library looks for the end of
// each as far as the template goes, and again after every tag it finds on the way, so what it reads
// is counted before it starts: from every opener to the first closer of its kind, or to the end. A
// tag's `%}` after another `%` counts as no closer, since the library may read the two as one pair.
func checkOpen(source string) error {
	work, output, tag := 0, len(source), len(source)
	for at := len(source) - 2; at >= 0; at-- {
		switch source[at : at+2] {
		case "}}":
			output = at
		case "%}":
			if at == 0 || source[at-1] != '%' {
				tag = at
			}
		case "{{":
			work += output - at
		case "{%":
			work += tag - at
		}
		if work > MaxOpenBytes {
			return fmt.Errorf("%w: too many of its tags are never closed", ErrTooMuchWork)
		}
	}
	return nil
}

// checkTags refuses a tag longer than MaxTagBytes and a range that is not two whole numbers at most
// MaxItems apart. A range is the one value a template can make as large as it likes in a few
// characters, and a filter given one builds all of it, so its size is fixed where the template is
// written: whatever else the library would take as a bound (a variable, an expression in
// parentheses) is refused.
func checkTags(source string) error {
	if err := checkOpen(source); err != nil {
		return err
	}
	for tok := range liveTokens(source) {
		if len(tok.Source) > MaxTagBytes {
			return fmt.Errorf("%w: a tag holds at most %d bytes", ErrTooMuchWork, MaxTagBytes)
		}
		code := stringPattern.ReplaceAllString(tok.Args, `""`)
		for _, m := range rangePattern.FindAllStringSubmatch(code, -1) {
			// Numbers of 32 bits, so that neither their distance nor a loop to the last one overflows.
			from, errFrom := strconv.ParseInt(m[1], 10, 32)
			to, errTo := strconv.ParseInt(m[2], 10, 32)
			if errFrom != nil || errTo != nil || to-from+1 > MaxItems {
				return fmt.Errorf("%w: a range holds at most %d numbers, not %s", ErrTooMuchWork, MaxItems, m[0])
			}
		}
		if strings.Contains(rangePattern.ReplaceAllString(code, ""), "..") {
			return fmt.Errorf("%w: a range takes two whole numbers, as in (1..10)", ErrTooMuchWork)
		}
	}
	return nil
}

// assignTag is Liquid's assign, counted and with its value measured.
func assignTag(source string) (func(io.Writer, render.Context) error, error) {
	stmt, err := expressions.ParseStatement(expressions.AssignStatementSelector, source)
	if err != nil {
		return nil, err
	}
	if len(stmt.Path) > 1 {
		return nil, errors.New("syntax error: dot notation in assign tag is not supported")
	}
	evaluate := render.Context.Evaluate
	if _, expression, _ := strings.Cut(source, "="); computes(expression) {
		evaluate = computed
	}
	return func(_ io.Writer, ctx render.Context) error {
		if err := charge(ctx, 0); err != nil {
			return ctx.WrapError(err)
		}
		value, err := evaluate(ctx, stmt.ValueFn)
		if err != nil {
			return err
		}
		if _, err := measured(value); err != nil {
			return ctx.WrapError(err)
		}
		ctx.Set(stmt.Assignment.Variable, value)
		return nil
	}, nil
}

// captureTag is Liquid's capture, counted and with its text measured.
func captureTag(node render.BlockNode) (func(io.Writer, render.Context) error, error) {
	name := strings.TrimSpace(node.Args)
	if name == "" || strings.ContainsAny(name, " \t") {
		return nil, fmt.Errorf("syntax error: capture tag requires exactly one variable name, got %q", node.Args)
	}
	return func(_ io.Writer, ctx render.Context) error {
		if err := charge(ctx, 0); err != nil {
			return ctx.WrapError(err)
		}
		// Bounded as it is written: a capture's own text never reaches the render's writer.
		var b strings.Builder
		if err := ctx.RenderChildren(&cappedWriter{w: &b, limit: MaxValueBytes, what: "a capture holds"}); err != nil {
			return err
		}
		ctx.Set(name, b.String())
		return nil
	}, nil
}

// filterSet records the standard filters as osteele/liquid defines them, so each can be registered
// measured instead.
type filterSet map[string]any

func (f filterSet) AddFilter(name string, fn any) { f[name] = fn }

var errorType = reflect.TypeFor[error]()

// guardFilters registers every standard filter so that its input, its arguments and its result are
// measured: none may be larger than one value may be, and b is spent by all of them. A filter's
// arguments are converted as before, but for the numbers of the bindings (argument), and it returns its
// result with an error.
func guardFilters(cfg *render.Config, b *budget) {
	std := filterSet{}
	filters.AddStandardFilters(std)
	for name, fn := range std {
		cfg.AddFilter(name, guarded(name, reflect.ValueOf(fn), b))
	}
}

func guarded(name string, fn reflect.Value, b *budget) any {
	t := fn.Type()
	in := make([]reflect.Type, t.NumIn())
	for i := range in {
		in[i] = loose(t.In(i))
	}
	sig := reflect.FuncOf(in, []reflect.Type{reflect.TypeFor[any](), errorType}, t.IsVariadic())
	return reflect.MakeFunc(sig, func(args []reflect.Value) []reflect.Value {
		fail := func(err error) []reflect.Value {
			return []reflect.Value{reflect.Zero(reflect.TypeFor[any]()), reflect.ValueOf(fmt.Errorf("%s: %w", name, err))}
		}
		// A filter computes with the numbers it is given, but for map, which hands them on.
		defer b.compute(name != "map")()
		for i, a := range args {
			args[i] = b.argument(name, a, t.In(i))
		}
		for _, a := range args {
			if a.Kind() == reflect.Func {
				continue
			}
			if err := b.read(a.Interface()); err != nil {
				return fail(err)
			}
		}
		if check, ok := multiplying[name]; ok {
			if err := check(args); err != nil {
				return fail(err)
			}
		}
		var out []reflect.Value
		if t.IsVariadic() {
			out = fn.CallSlice(args)
		} else {
			out = fn.Call(args)
		}
		var result any
		for _, o := range out {
			if o.Type().Implements(errorType) {
				if err, ok := reflect.TypeAssert[error](o); ok && err != nil {
					return fail(err)
				}
				continue
			}
			result = o.Interface()
		}
		if err := b.read(result); err != nil {
			return fail(err)
		}
		return []reflect.Value{reflect.ValueOf(&result).Elem(), reflect.Zero(errorType)}
	}).Interface()
}

// multiplying are the filters whose result can be many times their input: they are measured before
// they build it, not after.
var multiplying = map[string]func(args []reflect.Value) error{
	// replace puts the replacement in once per match, and an empty pattern matches between every
	// two characters.
	"replace": func(args []reflect.Value) error {
		s, old, repl := args[0].String(), args[1].String(), args[2].String()
		matches := strings.Count(s, old)
		return within(len(s) + matches*(len(repl)-len(old)))
	},
	// join puts the separator between every two items.
	"join": func(args []reflect.Value) error {
		items := args[0].Len()
		if items < 2 || args[1].Kind() != reflect.Func {
			return nil
		}
		sep := args[1].Call([]reflect.Value{reflect.ValueOf(" ")})[0].String()
		return within((items - 1) * len(sep))
	},
	// date pads a directive to the width written in it, up to 1 MiB for each.
	"date": func(args []reflect.Value) error {
		if args[1].Kind() != reflect.Func {
			return nil
		}
		format := args[1].Call([]reflect.Value{reflect.ValueOf("")})[0].String()
		n := len(format)
		for _, m := range dateWidthPattern.FindAllStringSubmatch(format, -1) {
			width, err := strconv.Atoi(m[1])
			if err != nil || width > MaxValueBytes {
				width = MaxValueBytes + 1
			}
			if n += width; n > MaxValueBytes {
				break
			}
		}
		return within(n)
	},
}

// dateWidthPattern is the width of a directive of a date format, as the date filter reads one.
var dateWidthPattern = regexp.MustCompile(`%[-_^#0]*(\d+)`)

// within refuses a result of n bytes larger than one value may be.
func within(n int) error {
	if n > MaxValueBytes {
		return fmt.Errorf("%w: a value holds at most %d bytes", ErrTooMuchWork, MaxValueBytes)
	}
	return nil
}

// read measures a value a filter takes or gives, and spends what it holds.
func (b *budget) read(v any) error {
	n, err := measured(v)
	if err != nil {
		return err
	}
	return b.spend(n)
}

// measured refuses a value larger than one value may be, and returns the work reading it counts as.
func measured(v any) (int, error) {
	bytes, items := 0, 0
	if !measure(reflect.ValueOf(v), &bytes, &items) {
		return 0, fmt.Errorf("%w: a value holds at most %d bytes and %d items", ErrTooMuchWork, MaxValueBytes, MaxItems)
	}
	return bytes + items*itemWork, nil
}

// measure adds the text and the items of v to bytes and items, and reports false as soon as either
// is past its bound.
func measure(v reflect.Value, bytes, items *int) bool {
	if !v.IsValid() {
		return true
	}
	if r, ok := reflect.TypeAssert[values.Range](v); ok {
		*items += max(0, r.Len())
		return *items <= MaxItems
	}
	if n, ok := reflect.TypeAssert[number](v); ok {
		*bytes += len(n.text)
		return *bytes <= MaxValueBytes
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return true
		}
		return measure(v.Elem(), bytes, items)
	case reflect.String:
		*bytes += v.Len()
		return *bytes <= MaxValueBytes
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			*bytes += v.Len()
			return *bytes <= MaxValueBytes
		}
		*items += v.Len()
		if *items > MaxItems {
			return false
		}
		for i := range v.Len() {
			if !measure(v.Index(i), bytes, items) {
				return false
			}
		}
	case reflect.Map:
		*items += v.Len()
		if *items > MaxItems {
			return false
		}
		iter := v.MapRange()
		for iter.Next() {
			if !measure(iter.Key(), bytes, items) || !measure(iter.Value(), bytes, items) {
				return false
			}
		}
	}
	return true
}
