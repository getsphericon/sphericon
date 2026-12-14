package clean

import "github.com/getsphericon/sphericon/internal/vocabulary/channels"

var partialInTest = map[channels.Channel]bool{channels.Email: true}

func ignoredTestComparison(c channels.Channel) bool {
	if c == channels.SMS {
		return true
	}
	return false
}
