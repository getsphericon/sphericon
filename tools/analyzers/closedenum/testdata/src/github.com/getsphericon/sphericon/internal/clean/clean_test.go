package clean

import "github.com/getsphericon/sphericon/internal/kernel/channels"

var partialInTest = map[channels.Channel]bool{channels.Email: true}

func ignoredTestComparison(c channels.Channel) bool {
	if c == channels.SMS {
		return true
	}
	return false
}
