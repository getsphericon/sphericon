package onsiteformdef

import (
	"encoding/json"
)

type editorField struct {
	MaxLength int    `json:"maxLength,omitempty"`
	Pattern   string `json:"pattern,omitempty"`
}

type editorBlock struct {
	Fields   map[string]editorField `json:"fields"`
	Single   bool                   `json:"single,omitempty"`
	Required bool                   `json:"required,omitempty"`
	// Conditional is a block the visitor does not always see.
	Conditional bool `json:"conditional,omitempty"`
}

// EditorRules exports the publication schema's authoring constraints for the frontend.
func EditorRules() ([]byte, error) {
	rules := struct {
		MaxBlocks int    `json:"maxBlocks"`
		Markup    string `json:"markup"`
		// SignupFormats are the formats that ask for an answer whatever their blocks.
		SignupFormats []Format               `json:"signupFormats"`
		Slots         map[Step][]string      `json:"slots"`
		Blocks        map[string]editorBlock `json:"blocks"`
	}{
		MaxBlocks: stepMaxBlocks,
		Markup:    markup.String(),
		Slots:     map[Step][]string{},
		Blocks:    map[string]editorBlock{},
	}
	for _, format := range formatOrder.Values() {
		if Format(format).RequiresSignup() {
			rules.SignupFormats = append(rules.SignupFormats, Format(format))
		}
	}
	for _, block := range blocks() {
		if block.capture {
			rules.Slots[StepCapture] = append(rules.Slots[StepCapture], block.name)
		}
		if block.success {
			rules.Slots[StepSuccess] = append(rules.Slots[StepSuccess], block.name)
		}
		item := editorBlock{Fields: map[string]editorField{}, Single: block.single, Required: block.missing != "", Conditional: block.conditional}
		for name, prop := range block.properties {
			if prop.MaxLength != nil {
				item.Fields[name] = editorField{MaxLength: *prop.MaxLength, Pattern: prop.Pattern}
			}
		}
		rules.Blocks[block.name] = item
	}
	return json.MarshalIndent(rules, "", "  ")
}
