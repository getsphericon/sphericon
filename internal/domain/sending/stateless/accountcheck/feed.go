package accountcheck

// FeedUse is what is known of the Warehouse feed of an account before it is checked.
type FeedUse struct {
	// Taken says that the Provider takes a feed, and Alone that it offers nothing else.
	Taken, Alone bool
	// TurningOn says that a Member is turning the feed on.
	TurningOn bool
}

// AsksOfFeed says whether a check of the account asks about its feed. An account with other uses is asked only when
// it has a feed or is about to get one: what a feed needs besides would be told as missing to somebody who wants
// none. turnedOn reads whether one is on, or paused.
func AsksOfFeed(use FeedUse, turnedOn func() (bool, error)) (bool, error) {
	if !use.Taken || use.Alone || use.TurningOn {
		return use.Taken, nil
	}
	return turnedOn()
}
