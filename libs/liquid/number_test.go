package liquid_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/liquid"
)

const (
	longID     = json.Number("9007199254740993")
	longAmount = json.Number("1234567890.123456789")
)

// A number of a decoded JSON document prints with the digits it was sent with, wherever it lies and
// whatever passes it on.
func TestANumberPrintsAsItWasSent(t *testing.T) {
	bindings := map[string]any{
		"id": longID, "amount": longAmount, "price": json.Number("19.90"), "count": json.Number("1500000"), "huge": json.Number("1e400"),
		"order": map[string]any{"id": longID, "lines": []any{
			map[string]any{"id": longID, "price": json.Number("20.50")},
			map[string]any{"id": json.Number("9007199254740995"), "price": json.Number("3.10")},
		}},
		"ids": []any{longID, longAmount},
	}
	for tmpl, want := range map[string]string{
		`{{ id }} {{ amount }} {{ price }} {{ count }} {{ huge }}`: "9007199254740993 1234567890.123456789 19.90 1500000 1e400",
		`{{ order.id }} {{ order["id"] }}`:                         "9007199254740993 9007199254740993",
		`{{ ids }}`:                                                "90071992547409931234567890.123456789",
		`{{ ids[0] }} {{ ids.last }}`:                              "9007199254740993 1234567890.123456789",
		`{% for line in order.lines %}{{ line.id }}={{ line.price }};{% endfor %}`:                  "9007199254740993=20.50;9007199254740995=3.10;",
		`{% for v in ids %}{{ ids[forloop.index0] }};{% endfor %}`:                                  "9007199254740993;1234567890.123456789;",
		`{% assign v = id %}{{ v }}`:                                                                "9007199254740993",
		`{% assign v = order.lines | map: "id" | sort | reverse %}{{ v | first }}`:                  "9007199254740995",
		`{% capture v %}{{ id }}{% endcapture %}{{ v }}`:                                            "9007199254740993",
		`{% if id > 1 %}{{ id }}{% endif %}{% case price %}{% when 19.9 %}{{ price }}{% endcase %}`: "900719925474099319.90",
		`{{ id | default: "none" }} {{ missing | default: id }}`:                                    "9007199254740993 9007199254740993",
		`{{ id | append: "/a" }} {{ count | prepend: "#" }}`:                                        "9007199254740993/a #1500000",
		`{{ ids | join: ", " }}`:                                                                    "9007199254740993, 1234567890.123456789",
		`{{ ids | first }} {{ ids | last }} {{ ids | uniq | compact | concat: ids | size }}`:        "9007199254740993 1234567890.123456789 4",
		`{{ order.lines | where: "price", 3.1 | map: "id" }}`:                                       "9007199254740995",
		`{{ order.lines | sort: "price" | map: "price" | join: " " }}`:                              "3.10 20.50",
	} {
		t.Run(tmpl, func(t *testing.T) {
			got, err := liquid.Render(tmpl, bindings)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

// Markup and JSON carry the same digits as a plain text.
func TestANumberKeepsItsDigitsInMarkupAndJSON(t *testing.T) {
	bindings := map[string]any{"order": map[string]any{"id": longID, "amounts": []any{longAmount, json.Number("19.90")}}}

	markup, err := liquid.RenderHTML(`<b>{{ order.id }}</b>{{ order.amounts | last }}`, bindings)
	require.NoError(t, err)
	parts, err := liquid.RenderJSON(`{{ order.id }} "{{ order.id }}" {{ order.id | json }} {{ order | json | safe }} {{ order | inspect | safe }}`, bindings)
	require.NoError(t, err)

	object := `{"amounts":[1234567890.123456789,19.90],"id":9007199254740993}`
	assert.Equal(t, "<b>9007199254740993</b>19.90", markup)
	assert.Equal(t, `9007199254740993 "9007199254740993" 9007199254740993 `+object+" "+object, parts)
}

// A number compares and calculates as a number.
func TestANumberComparesAndCalculates(t *testing.T) {
	for _, v := range []json.Number{"150", "150.0", "1.5e2"} {
		for tmpl, want := range map[string]string{
			`{% if v > 100 %}yes{% else %}no{% endif %}`:                       "yes",
			`{% if 100 > v %}yes{% else %}no{% endif %}`:                       "no",
			`{% if v == 150 %}yes{% else %}no{% endif %}`:                      "yes",
			`{% if 150 == v %}yes{% else %}no{% endif %}`:                      "yes",
			`{% if v == "150" %}yes{% else %}no{% endif %}`:                    "no",
			`{% unless v <= 100 %}yes{% endunless %}`:                          "yes",
			`{% case v %}{% when 1 %}one{% when 150 %}match{% endcase %}`:      "match",
			`{% case 150 %}{% when v %}match{% endcase %}`:                     "match",
			`{{ v | plus: 1 }}`:                                                "151",
			`{{ 1 | plus: v }}`:                                                "151",
			`{{ v | times: 2 }}`:                                               "300",
			`{{ v > 100 }} {{ 100 > v }}`:                                      "true false",
			`{% assign big = v > 100 %}{{ big }}`:                              "true",
			`{% assign w = v %}{% if w > 100 %}{{ w | minus: 50 }}{% endif %}`: "100",
		} {
			t.Run(v.String()+" "+tmpl, func(t *testing.T) {
				got, err := liquid.Render(tmpl, map[string]any{"v": v})
				require.NoError(t, err)
				assert.Equal(t, want, got)
			})
		}
	}
}

// Whatever a template computes from a number is what it computes from the float64 of the same value,
// however the number is written: every filter that takes a number, and every place an expression
// reads one. The two render alike, a failure included.
func TestANumberIsReadAsItsFloat(t *testing.T) {
	bound := func(v, w, i any) map[string]any {
		return map[string]any{
			"v": v, "w": w, "i": i, "names": []any{"Free", "Pro", "Team"}, "text": "a long text of many words", "list": []any{v, w, i, v},
			"rows": []any{map[string]any{"n": v}, map[string]any{"n": w}, map[string]any{"n": i}, map[string]any{}},
		}
	}
	sent := bound(json.Number("1767052800.0"), json.Number("-2.50"), json.Number("1.0"))
	floats := bound(1767052800.0, -2.5, 1.0)
	for _, tmpl := range []string{
		`{{ w | abs }}`, `{{ w | ceil }}`, `{{ w | floor }}`, `{{ w | round }}`, `{{ 2.345 | round: i }}`,
		`{{ v | plus: w }}`, `{{ v | minus: w }}`, `{{ w | times: w }}`, `{{ v | modulo: 7 }}`, `{{ 7 | modulo: w }}`,
		`{{ v | divided_by: 3 }}`, `{{ 7 | divided_by: w }}`, `{{ w | divided_by: i }}`, `{{ v | divided_by: 0 }}`,
		`{{ w | at_least: 3 }}`, `{{ v | at_most: 3 }}`, `{{ 1 | at_least: 0 | plus: i }}`,
		`{{ v | date: "%Y-%m-%d" }}`, `{{ i | pluralize: "one", "many" }}`, `{{ v | pluralize: "one", "many" }}`,
		`{{ v | size }}`, `{{ v.size }}`, `{{ v.missing }}`, `{{ v[0] }}`, `{{ v | type }}`, `{{ v | slice: 0 }}`,
		`{{ text | slice: i, 3 }}`, `{{ text | slice: 0, i }}`, `{{ text | truncate: i, "" }}`, `{{ text | truncatewords: i }}`,
		`{{ names[i] }}`, `{% assign n = names[i] %}{{ n }}`, `{% assign a = "x,y" | split: "," %}{{ a[i] | upcase }}`,
		`{{ list | sum }}`, `{{ rows | sum: "n" }}`, `{{ list | uniq | size }}`, `{{ list | size }}`,
		`{% assign s = list | sort %}{{ s[0] | plus: 0 }} {{ s | last | plus: 0 }}`,
		`{{ rows | where: "n", i | size }}`, `{{ rows | where: "n" | size }}`, `{{ list | sort_natural | size }}`,
		`{% if list contains v %}in{% endif %}`, `{% if list contains 1 %}in{% endif %}`, `{{ list contains w }}`,
		`{% if names contains v %}in{% else %}out{% endif %}`, `{% if v %}set{% endif %}`, `{{ v and w }}`,
		`{% if v == list[0] %}same{% endif %}`, `{% if v != w and w < i %}ordered{% endif %}`,
		`{% for x in v %}x{% else %}none{% endfor %}`, `{% for x in names limit: i %}{{ x }}{% endfor %}`,
		`{% for x in list %}{% if x > 0 %}{{ x | plus: 1 }} {% endif %}{% endfor %}`,
		`{% tablerow x in names cols: i %}{{ x }}{% endtablerow %}`, `{{ (1..i) }}`,
		`{{ v | first }}`, `{{ v | join: "-" }}`, `{{ v | map: "n" }}`,
	} {
		t.Run(tmpl, func(t *testing.T) {
			want, wantErr := liquid.Render(tmpl, floats)
			got, err := liquid.Render(tmpl, sent)
			assert.Equal(t, want, got)
			assert.Equal(t, wantErr, err)
		})
	}
}

// A render writes nothing into the bindings it is given: one send's are read by its subject and its body.
func TestARenderLeavesItsBindingsAsTheyWere(t *testing.T) {
	bindings := map[string]any{"order": map[string]any{"ids": []any{longID}}}

	_, err := liquid.Render(`{{ order.ids | first }}`, bindings)

	require.NoError(t, err)
	assert.Equal(t, map[string]any{"order": map[string]any{"ids": []any{longID}}}, bindings)
}
