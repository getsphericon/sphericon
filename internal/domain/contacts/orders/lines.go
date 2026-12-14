package orders

import (
	"encoding/json"
	"math"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Line is one line of an Order (ADR 0162): a copy of a product of its latest Order Completed or
// Order Updated, with the keys of the contract's LineKeys that the product held and nothing else. It holds no
// personal data, so it crosses the queue and stays on an anonymous Order.
type Line = map[string]any

// LinesOf reads the lines of the `products` of an order Event's properties, in the order the Event
// sent them. A product that is no object, or holds none of the keys with a text, number or boolean
// value, is skipped, and so is a key of another value: an entry never refuses the Event. It is nil
// when the Event sent no list of products, and an empty list, which says the Order has no line, when
// it sent a list that held none.
func LinesOf(props map[string]any) []Line {
	products, ok := props[propProducts].([]any)
	if !ok {
		return nil
	}
	lines := make([]Line, 0, len(products))
	for _, product := range products {
		fields, ok := product.(map[string]any)
		if !ok {
			continue
		}
		line := Line{}
		for _, key := range conditiontree.LineKeys {
			if v, ok := fields[string(key)]; ok && scalar(v) {
				line[string(key)] = v
			}
		}
		if len(line) > 0 {
			lines = append(lines, line)
		}
	}
	return lines
}

// productsOf is lines as the list of products an Event's properties hold, which LinesOf reads again.
func productsOf(lines []Line) []any {
	products := make([]any, len(lines))
	for i, l := range lines {
		products[i] = l
	}
	return products
}

// scalar reports whether v is a JSON text, boolean or finite number.
func scalar(v any) bool {
	switch v := v.(type) {
	case string, bool, json.Number, int, int32, int64:
		return true
	case float64:
		return !math.IsNaN(v) && !math.IsInf(v, 0)
	}
	return false
}
