package onsiteformdef

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// Content holds Puck Data verbatim. An incomplete draft can be saved, but only a document
// that passes publication checks may be displayed or accept answers.
type Content struct {
	raw json.RawMessage
}

// ContentFromJSON takes the document from the site's request.
func ContentFromJSON(raw json.RawMessage) Content {
	return Content{raw: raw}
}

// ContentJSON returns the original Puck Data for the Form host response.
func ContentJSON(c Content) json.RawMessage { return c.raw }

func (c Content) MarshalJSON() ([]byte, error) {
	return c.raw.MarshalJSON()
}

func (c *Content) UnmarshalJSON(data []byte) error {
	return c.raw.UnmarshalJSON(data)
}

// Equal ignores insignificant serialization changes, including object key reordering by PostgreSQL.
func (c Content) Equal(other Content) bool {
	return bytes.Equal(c.canonical(), other.canonical())
}

func (c Content) canonical() []byte {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(c.raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return c.raw
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return c.raw
	}
	return encoded
}

type block struct {
	Type  string `json:"type"`
	Props struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Text  string `json:"text"`
		URL   string `json:"url"`
		Alt   string `json:"alt"`
	} `json:"props"`
}

type document struct {
	Root struct {
		Props struct {
			Capture []block `json:"capture"`
			Success []block `json:"success"`
		} `json:"props"`
	} `json:"root"`
}

// Answers are the only visitor input fields declared by the approved document.
type Answers struct {
	Email               bool
	FirstName           bool
	PermissionStatement string
}

func (c Content) Answers() (Answers, error) {
	var doc document
	if err := json.Unmarshal(c.raw, &doc); err != nil {
		return Answers{}, fmt.Errorf("read On-site form answers: %w", err)
	}
	var answers Answers
	for _, block := range doc.Root.Props.Capture {
		switch block.Type {
		case emailBlock:
			answers.Email = true
		case firstNameBlock:
			answers.FirstName = true
		case permissionBlock:
			answers.PermissionStatement = block.Props.Label
		}
	}
	return answers, nil
}

// ChecksInbox reports whether the success step holds a "check your inbox" block (ADR 0428).
func (c Content) ChecksInbox() (bool, error) {
	var doc document
	if err := json.Unmarshal(c.raw, &doc); err != nil {
		return false, fmt.Errorf("read On-site form success step: %w", err)
	}
	return slices.ContainsFunc(doc.Root.Props.Success, func(b block) bool { return b.Type == checkInboxBlock }), nil
}

// AnswerControls are the types of the blocks a visitor answers with: a field, a checkbox or the
// submit button, each held once by a form and only in its capture step.
func AnswerControls() []string {
	var types []string
	for _, def := range blocks() {
		if def.single {
			types = append(types, def.name)
		}
	}
	return types
}

// Purpose reads what the document does: one with no answer control only shows a notice. The list's
// filter reads the same from the stored document (onsiteforms.asksInput).
func (c Content) Purpose() Purpose {
	var doc document
	if err := json.Unmarshal(c.raw, &doc); err != nil {
		return PurposeNotice
	}
	controls := AnswerControls()
	for _, block := range doc.Root.Props.Capture {
		if slices.Contains(controls, block.Type) {
			return PurposeCapture
		}
	}
	return PurposeNotice
}

// TargetHosts lists the hosts reached by links and images in both steps.
func (c Content) TargetHosts() (links, images []string, err error) {
	var doc document
	if err := json.Unmarshal(c.raw, &doc); err != nil {
		return nil, nil, fmt.Errorf("read On-site form targets: %w", err)
	}
	byName := blocksByName(blocks())
	for _, step := range [][]block{doc.Root.Props.Capture, doc.Root.Props.Success} {
		for _, block := range step {
			host := targetHost(block.Props.URL)
			if host == "" {
				continue
			}
			switch byName[block.Type].target {
			case linkTarget:
				links = append(links, host)
			case imageTarget:
				images = append(images, host)
			case noTarget:
			}
		}
	}
	return links, images, nil
}
