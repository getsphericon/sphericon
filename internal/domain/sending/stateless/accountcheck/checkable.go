package accountcheck

// Checkable tells whether the check of a Connection's account is not refused as unsupported: an
// authorized external account never is, and any other is by what its Provider's manifest says,
// whoever holds its settings.
func Checkable(externalAccount, setupUnsupported bool) bool {
	return externalAccount || !setupUnsupported
}
