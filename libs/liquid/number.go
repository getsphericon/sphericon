package liquid

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/osteele/liquid/expressions"
	"github.com/osteele/liquid/render"
	"github.com/osteele/liquid/values"
)

// A number of a decoded JSON document (json.Number) prints with the digits it was sent with, and
// compares and calculates as the float64 of the same value. The library knows a json.Number only as a
// string, and a float64 has no room for the digits, so a render binds each one as a number, one of the
// library's drops: a value that says what the library reads in its place. It is read as its digits
// where a value is written or handed on (an output, an assign, a filter's text), and as its float64
// where one is computed with (budget.computing): in the expression of any other tag, in an expression
// that compares, and inside a filter.

// number is a JSON number bound to one render.
type number struct {
	text   string
	float  float64
	render *budget
}

// ToLiquid is what the library reads in place of the number.
func (n number) ToLiquid() any {
	if n.render.computing {
		return n.float
	}
	return digits{Value: values.ValueOf(n.float), number: n}
}

func (n number) String() string { return n.text }

// MarshalJSON writes the number as it was sent, for the json and inspect filters.
func (n number) MarshalJSON() ([]byte, error) { return []byte(n.text), nil }

// digits is a number read to be written or handed on: the value of its float64, which stays the
// number when an expression ends on it.
type digits struct {
	values.Value

	number number
}

func (d digits) Interface() any { return d.number }

func (d digits) String() string { return d.number.text }

// bind is v, a value of the bindings, with each json.Number in it bound to the render of b, at any
// depth, and whether it holds one. What holds none is v itself, and v is never written to. A number a
// float64 already prints and hands on as it was sent is bound as that float64, and one past every
// float64 (1e400) as its text.
func (b *budget) bind(v any) (bound any, changed bool) {
	switch v := v.(type) {
	case json.Number:
		text := v.String()
		f, err := v.Float64()
		if err != nil {
			return text, true
		}
		if text == strconv.FormatFloat(f, 'f', -1, 64) && text == fmt.Sprint(f) {
			return f, true
		}
		return number{text: text, float: f, render: b}, true
	case map[string]any:
		var out map[string]any
		for k, item := range v {
			if to, changed := b.bind(item); changed {
				if out == nil {
					out = maps.Clone(v)
				}
				out[k] = to
			}
		}
		if out != nil {
			return out, true
		}
	case []any:
		var out []any
		for i, item := range v {
			if to, changed := b.bind(item); changed {
				if out == nil {
					out = slices.Clone(v)
				}
				out[i] = to
			}
		}
		if out != nil {
			return out, true
		}
	}
	return v, false
}

// computing has the numbers of the render of ctx read as their float64 until the function it returns is called.
func computing(ctx render.Context) func() {
	b, ok := ctx.Get(budgetKey).(*budget)
	if !ok {
		return func() {}
	}
	return b.compute(true)
}

// compute sets whether numbers are read as their float64, until the function it returns is called.
func (b *budget) compute(computing bool) func() {
	before := b.computing
	b.computing = computing
	return func() { b.computing = before }
}

// computed is the value of an expression that reads numbers as their float64: that of every tag, but
// for an assign that hands a value on.
func computed(ctx render.Context, expr expressions.Expression) (any, error) {
	defer computing(ctx)()
	return ctx.Evaluate(expr)
}

// equal is the library's equality of two values, with the numbers in them read as their float64.
func equal(ctx render.Context, a, b any) bool {
	defer computing(ctx)()
	return values.Equal(a, b)
}

var (
	// computesPattern is what makes the library itself read a number rather than hand it on: a
	// comparison, and an index of an array.
	computesPattern = regexp.MustCompile(`[<>=]|\bcontains\b|\[`)
	// plainIndexPattern is an index that is no number of the bindings.
	plainIndexPattern = regexp.MustCompile(`\[\s*(?:""|-?\d+|forloop\.\w+)\s*\]`)
)

// computes reports whether expression, that of an output or of an assign, reads numbers as their
// float64. It is decided for the whole expression, so what `ids[event.properties.n]` picks prints as
// its float64 does.
func computes(expression string) bool {
	code := stringPattern.ReplaceAllString(expression, `""`)
	return computesPattern.MatchString(plainIndexPattern.ReplaceAllString(code, ""))
}

// computeOutputs has each output of nodes that computes read numbers as their float64. The library
// evaluates an output itself, with no hook, so the output is put in a block that turns the numbers.
func computeOutputs(nodes []render.Node) error {
	for i, node := range nodes {
		switch node := node.(type) {
		case *render.SeqNode:
			if err := computeOutputs(node.Children); err != nil {
				return err
			}
		case *render.BlockNode:
			if err := computeOutputs(node.Body); err != nil {
				return err
			}
			for _, clause := range node.Clauses {
				if err := computeOutputs(clause.Body); err != nil {
					return err
				}
			}
		case *render.ObjectNode:
			if !computes(node.Args) {
				continue
			}
			block, err := computingBlock(node)
			if err != nil {
				return err
			}
			nodes[i] = block
		}
	}
	return nil
}

// computingTag is the name a computingBlock goes by: a render looks a block up by its name, so it is
// one the engines have.
const computingTag = "if"

// computingBlock is a block that renders output with numbers read as their float64. The library makes a
// block with a renderer of ours only out of a template.
func computingBlock(output *render.ObjectNode) (*render.BlockNode, error) {
	cfg := render.NewConfig()
	cfg.AddBlock(computingTag).Renderer(func(w io.Writer, ctx render.Context) error {
		defer computing(ctx)()
		return ctx.RenderChildren(w)
	})
	root, err := cfg.Compile("{% "+computingTag+" %}{% end"+computingTag+" %}", output.SourceLoc)
	if err != nil {
		return nil, err
	}
	seq, ok := root.(*render.SeqNode)
	if !ok || len(seq.Children) != 1 {
		return nil, fmt.Errorf("a block compiled to %T", root)
	}
	block, ok := seq.Children[0].(*render.BlockNode)
	if !ok {
		return nil, fmt.Errorf("a block compiled to %T", seq.Children[0])
	}
	block.SourceLoc, block.Source, block.Body = output.SourceLoc, output.Source, []render.Node{output}
	return block, nil
}

// handedOn are the filters that take a value of any type and give it back or write it: they get a
// number as it was sent, and every other filter its float64.
var handedOn = map[string]bool{"default": true, "json": true, "inspect": true}

// argument is a filter's argument as the parameter of the type t takes it.
func (b *budget) argument(filter string, arg reflect.Value, t reflect.Type) reflect.Value {
	if items, ok := reflect.TypeAssert[[]any](arg); ok {
		return reflect.ValueOf(numbersOf(filter, items))
	}
	if arg.Kind() != reflect.Interface {
		return arg
	}
	value := arg.Interface()
	if value == nil {
		return reflect.Zero(t)
	}
	if d, ok := value.(digits); ok {
		value = d.number.float
		if handedOn[filter] {
			value = d.number
		}
	}
	if t.Kind() == reflect.Interface {
		return reflect.ValueOf(&value).Elem()
	}
	// It panics with the library's own error, as the library does on an argument it converts itself.
	return reflect.ValueOf(values.MustConvert(value, t))
}

// numbersOf is the array a filter takes. Its numbers stay as they were sent, and the library compares
// them as their float64; a filter that would not, a sum and the search for repeats, gets what it needs.
func numbersOf(filter string, items []any) []any {
	if !slices.ContainsFunc(items, isNumber) {
		return items
	}
	out := make([]any, 0, len(items))
	seen := map[float64]bool{}
	for _, item := range items {
		if d, ok := item.(digits); ok {
			item = d.number
		}
		n, sent := item.(number)
		f, plain := item.(float64)
		switch {
		case sent && filter == "sum":
			item = n.float
		case sent && filter == "uniq":
			f, plain = n.float, true
		}
		if plain && filter == "uniq" {
			if seen[f] {
				continue
			}
			seen[f] = true
		}
		out = append(out, item)
	}
	return out
}

func isNumber(item any) bool {
	switch item.(type) {
	case number, digits:
		return true
	}
	return false
}

// loose is the type a filter's parameter of the type t is registered with. The library converts an
// argument before the filter sees it and knows no number of ours, so a parameter it would turn a number
// into takes any value, and argument converts it. A text it makes of a number itself, by its String.
func loose(t reflect.Type) reflect.Type {
	switch t {
	case reflect.TypeFor[int](), reflect.TypeFor[float64](), reflect.TypeFor[time.Time]():
		return reflect.TypeFor[any]()
	}
	return t
}
