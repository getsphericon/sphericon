package ratio

// Rate is a figure as the (numerator, denominator, rate) triple of ADR 0011. Rate is nil when it is
// undefined, never reported as 0: the Denominator is zero or under the figure's floor.
type Rate struct {
	Numerator, Denominator int
	Rate                   *float64
}

// New is numerator over denominator, undefined while the denominator is under floor (and always
// when it is zero). A figure with no floor passes 0.
func New(numerator, denominator, floor int) Rate {
	r := Rate{Numerator: numerator, Denominator: denominator}
	if denominator > 0 && denominator >= floor {
		r.Rate = new(float64(numerator) / float64(denominator))
	}
	return r
}
