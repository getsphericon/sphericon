package liquid

import (
	"strings"

	"github.com/maypok86/otter/v2"
	"github.com/osteele/liquid/parser"
	"github.com/osteele/liquid/render"
)

const (
	// maxCachedWeight is how much the compiled trees kept may weigh together (entryWeight).
	maxCachedWeight = 8 << 20
	// maxCachedSource is the largest source whose tree is kept; a larger one is compiled on every
	// render rather than push out the trees of many ordinary messages.
	maxCachedSource = 256 << 10
	// entryOverhead is what an entry weighs besides its source, so that many short sources (the
	// subjects of many Broadcasts) are bounded too.
	entryOverhead = 256
	// markWeight is what an output or a tag weighs besides its source: its node, its token, its
	// compiled expression and the text node after it take many times the few bytes it is written in.
	markWeight = 512
)

// compiledKey is a source as one engine compiled it: the engines register the same tags but
// escape differently, so a tree belongs to the engine that built it.
type compiledKey struct {
	engine *boundedEngine
	source string
}

// entryWeight is what a kept tree weighs: its source, its outputs and tags, and the entry's
// overhead. One that outweighs the whole cache weighs just more than it, and is not kept.
func entryWeight(k compiledKey, _ render.Node) uint32 {
	marks := strings.Count(k.source, "{{") + strings.Count(k.source, "{%")
	return uint32(min(len(k.source)+marks*markWeight+entryOverhead, maxCachedWeight+1)) //nolint:gosec // G115: at most maxCachedWeight+1
}

// compiledTrees are the trees the engines compiled. A Broadcast renders its subject and body once
// per recipient, so each is compiled once rather than per recipient.
//
// A compiled tree holds no state of a render, so one tree serves concurrent renders: osteele/liquid
// v1.9.2 keeps a render's variables, its partials and its trim state in the render's own context
// (render.Render, nodeContext, trimWriter), its nodes and compiled expressions are closures over
// what was parsed and are only read when rendered, and the tags of tags.go keep a loop's counters
// and cycles in the render's bindings. TestACompiledTreeServesConcurrentRenders pins it under the
// race detector; an upgrade of the library reads its render package again.
var compiledTrees = otter.Must(&otter.Options[compiledKey, render.Node]{
	MaximumWeight: maxCachedWeight,
	Weigher:       entryWeight,
})

// compiled is the tree of source, compiled on the first render of it: its tags are checked
// (checkTags) and it is parsed only then. A source that does not compile is not kept.
func (e *boundedEngine) compiled(source string) (render.Node, error) {
	key := compiledKey{engine: e, source: source}
	if root, ok := compiledTrees.GetIfPresent(key); ok {
		return root, nil
	}
	if err := checkTags(source); err != nil {
		return nil, err
	}
	root, err := e.cfg.Compile(source, parser.SourceLoc{})
	if err != nil {
		return nil, err
	}
	if err := computeOutputs([]render.Node{root}); err != nil {
		return nil, err
	}
	if len(source) <= maxCachedSource {
		compiledTrees.Set(key, root)
	}
	return root, nil
}
