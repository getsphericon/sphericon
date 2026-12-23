package onsiteformdef

// Step is the id of a Form step.
type Step string

// Until the content is a graph of Form steps (ADR 0313) every version holds exactly these two.
const (
	StepCapture Step = "capture"
	StepSuccess Step = "success"
)
