package jsonvalue_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
)

type doc struct {
	Name  string            `json:"name"`
	Parts []json.RawMessage `json:"parts"`
}

func TestDocumentsSpelledOtherwiseAreTheSame(t *testing.T) {
	a := doc{Name: "x", Parts: []json.RawMessage{json.RawMessage(`{"a":1,"b":[true]}`)}}
	b := doc{Name: "x", Parts: []json.RawMessage{json.RawMessage(`{ "b": [ true ], "a": 1 }`)}}

	assert.True(t, jsonvalue.Same(a, b))
}

func TestDocumentsOfOtherValuesDiffer(t *testing.T) {
	a := doc{Name: "x", Parts: []json.RawMessage{json.RawMessage(`{"a":1}`)}}

	assert.False(t, jsonvalue.Same(a, doc{Name: "x", Parts: []json.RawMessage{json.RawMessage(`{"a":2}`)}}))
	assert.False(t, jsonvalue.Same(a, doc{Name: "y", Parts: a.Parts}))
	assert.False(t, jsonvalue.Same(a, doc{Name: "x", Parts: []json.RawMessage{json.RawMessage(`{"a":`)}}), "a document that does not encode is no match")
}

func TestTheDepthOfADocumentCountsItsBracketsOutsideStrings(t *testing.T) {
	for name, tc := range map[string]struct {
		doc  string
		want bool
	}{
		"at the limit":                      {`{"a":[1]}`, false},
		"past the limit":                    {`{"a":[{}]}`, true},
		"siblings do not add up":            {`[[],[],{}]`, false},
		"brackets in a string":              {`["[[[{{{"]`, false},
		"a string with an escaped quote":    {`["\"[[["]`, false},
		"a string that ends in a backslash": {`["\\",[[1]]]`, true},
	} {
		t.Run(name, func(t *testing.T) {
			got := jsonvalue.DeeperThan([]byte(tc.doc), 2)

			assert.Equal(t, tc.want, got)
		})
	}
}
