// Package volumejump decides whether a Sending domain's volume jumped (ADR 0272, ADR 0273, ADR
// 0312): the one rule the Broadcast's review judges its Recipients by and the Staff list the messages
// sent in 24 hours. The numbers are the decision's, with no configuration.
package volumejump

// A jump is more than Floor messages, and more than Factor times the domain's busiest day over the
// BusiestDayDays Report days before.
const (
	Floor          = 1000
	Factor         = 2
	BusiestDayDays = 90
)

// Jumped reports whether volume messages are a jump for a domain whose busiest day before them was
// busiest messages; a domain with no history counts as zero.
func Jumped(volume, busiest int) bool {
	return volume > Floor && volume > Factor*busiest
}
