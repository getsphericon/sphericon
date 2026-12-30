package accountcheck

// FeedUse is what is known of the Warehouse feed of an account before it is checked.
type FeedUse struct {
	// Taken says that the Provider takes a feed, and Alone that it offers nothing else.
	Taken, Alone bool
	// Wanted says that the account has a feed, a paused one too, or is about to get one.
	Wanted bool
}

// AsksOfFeed says whether a check of the account asks about its feed. An account with other uses is asked only when
// a feed is wanted: what it needs besides would be told as missing to somebody who wants none.
func AsksOfFeed(use FeedUse) bool { return use.Taken && (use.Alone || use.Wanted) }
