package onsiteformdef

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Format is how an On-site form is shown to a visitor.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new format is added by adding
// its constant, then following the lint errors, which name formatOrder below among the tables and
// switches that do not list it.
type Format string

const (
	FormatPopup    Format = "popup"
	FormatSlideIn  Format = "slide-in"
	FormatBar      Format = "bar"
	FormatEmbedded Format = "embedded"
)

// formatOrder is every format, in the order its column lists them.
var formatOrder = closedset.Order[Format]{
	FormatPopup:    0,
	FormatSlideIn:  1,
	FormatBar:      2,
	FormatEmbedded: 3,
}

// Values is every format, as an ent enum column takes them.
func (Format) Values() []string { return formatOrder.Values() }

// RequiresSignup reports whether a form of the format must ask for an answer. A popup must; another
// format may also show a notice with no answer control (ADR 0085).
func (f Format) RequiresSignup() bool { return f == FormatPopup }

// Purpose is what a version's content does, read from its blocks: it asks the visitor for an answer,
// or only shows a notice.
type Purpose string

const (
	PurposeCapture Purpose = "capture"
	PurposeNotice  Purpose = "notice"
)

// FigureDevice is the kind of device an interaction of a form was accepted from, as the daily figures
// count it: Device's members, and unknown for one that tells neither.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new device is added by adding
// its constant, then following the lint errors, which name figureDeviceOrder below among the tables
// and switches that do not list it.
type FigureDevice string

const (
	FigureDeviceDesktop FigureDevice = "desktop"
	FigureDeviceMobile  FigureDevice = "mobile"
	FigureDeviceUnknown FigureDevice = "unknown"
)

// figureDeviceOrder is every figure device, in the order its column lists them.
var figureDeviceOrder = closedset.Order[FigureDevice]{
	FigureDeviceDesktop: 0,
	FigureDeviceMobile:  1,
	FigureDeviceUnknown: 2,
}

// Values is every figure device, as an ent enum column takes them.
func (FigureDevice) Values() []string { return figureDeviceOrder.Values() }
