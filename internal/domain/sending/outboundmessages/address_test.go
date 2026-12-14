package outboundmessages_test

import "github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"

// addr is a literal address of a test, in its Email case: a test that writes one wrongly panics.
func addr(raw string) emailaddress.Address {
	a, err := emailaddress.Parse(raw)
	if err != nil {
		panic(err)
	}
	return a
}
