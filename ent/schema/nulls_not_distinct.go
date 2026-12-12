package schema

// NullsNotDistinctIndexes are the unique indexes, by name, whose NULLs count as one value (NULLS NOT
// DISTINCT, Postgres 15 and later, postgres.MinMajor): a row whose column is null conflicts with
// another whose column is null too. ent's index annotation cannot say it, so the migration's diff
// (internal/infra/devdb) adds it to these indexes of the ent schema.
func NullsNotDistinctIndexes() []string {
	return []string{
		ActiveEnrollmentIndex, FrequencyCapIndex, SendingWindowIndex, HoldSetterKeyIndex,
		// One Visitor per id in the tracker's namespace, which has no Event source.
		VisitorIndex,
		// One opt-out, and one stamp, per Sending source: only an Automation's names one.
		UnsubscribeSourceIndex, ConsentStampSourceIndex,
		// One unapproved row per author of an object: a User's own has no token, a Workspace's API
		// token no User (AuthorMixin).
		AuthorsUnapprovedIndex("Broadcast"), AuthorsUnapprovedIndex("Segment"), AuthorsUnapprovedIndex("EmailTemplate"),
		AuthorsUnapprovedIndex("Automation"), AuthorsUnapprovedIndex("Rule"),
	}
}
