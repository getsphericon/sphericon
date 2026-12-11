package orders

import (
	"encoding/json"
	"math"
)

// Line is one line of an Order (ADR 0162): a copy of a product of its latest Order Completed or
// Order Updated, with the keys of lineKeys that the product held and nothing else. It holds no
// personal data, so it crosses the queue and stays on an anonymous Order.
type Line = map[string]any

// lineKeys are the keys of a product that a line keeps, which a line filter tests (ADR 0180).
var lineKeys = []string{"product_id", "sku", "name", "category", "brand", "variant", "quantity", "price"}

// LinesOf reads the lines of the `products` of an order Event's properties, in the order the Event
// sent them. A product that is no object, or holds none of the keys with a text, number or boolean
// value, is skipped, and so is a key of another value: an entry never refuses the Event. It is nil
// when the Event sent no list of products, and an empty list, which says the Order has no line, when
// it sent a list that held none.
func LinesOf(props map[string]any) []Line {
	var products []any
	switch p := props[propProducts].(type) {
	case []any:
		products = p
	case []Line:
		if p == nil {
			return nil
		}
		for _, l := range p {
			products = append(products, l)
		}
	default:
		return nil
	}
	lines := make([]Line, 0, len(products))
	for _, product := range products {
		fields, ok := product.(map[string]any)
		if !ok {
			continue
		}
		line := Line{}
		for _, key := range lineKeys {
			if v, ok := fields[key]; ok && scalar(v) {
				line[key] = v
			}
		}
		if len(line) > 0 {
			lines = append(lines, line)
		}
	}
	return lines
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
