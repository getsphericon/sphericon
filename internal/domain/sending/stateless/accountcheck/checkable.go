package accountcheck

// Checkable tells whether a Connection has an account to check: one its Provider authorizes by
// OAuth, one a Member or the Provider has authorized, or settings the Workspace may change.
func Checkable(oauthProvider, externalAccount, canChangeAuthorization bool) bool {
	return oauthProvider || externalAccount || canChangeAuthorization
}
