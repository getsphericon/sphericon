package automationstep

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// SkipReason is why an Enrollment moved on from a Step without doing it, kept on the Step's record
// beside the outcome `skipped` (ADR 0124): the one column of every skipped Step. A skipped entry
// of an Automation keeps its reason under the same type (ADR 0311). A send Step gives
// its send's reason (the first ten, skipreason.Reason's, which the Outbound message keeps too), an
// Enroll step the reason of the entry into its target (ADR 0125), and a Set field or a Notify step
// the reason it did nothing.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new reason is added by adding
// its constant, then following the lint errors, which name order below.
type SkipReason string

// The reasons a send Step is skipped: skipreason.Reason's, under the same values.
const (
	SkipSuppressed             SkipReason = "suppressed"
	SkipUnsubscribedEverything SkipReason = "unsubscribed_everything"
	SkipUnsubscribedSource     SkipReason = "unsubscribed_source"
	SkipControlGroup           SkipReason = "control_group"
	SkipNoConfirmation         SkipReason = "no_confirmation"
	SkipAddressNotVerified     SkipReason = "address_not_verified"
	SkipNoDestination          SkipReason = "no_destination"
	SkipContactErased          SkipReason = "contact_erased"
	SkipNoLocalTime            SkipReason = "no_local_time"
	SkipFrequencyCap           SkipReason = "frequency_cap"
)

// The reasons an Enroll step is skipped: the entry checks' reasons, and the two that make no check.
const (
	SkipNoEnrollmentKey   SkipReason = "no_enrollment_key"
	SkipCycle             SkipReason = "cycle"
	SkipActiveEnrollment  SkipReason = "active_enrollment"
	SkipOnce              SkipReason = "once"
	SkipCooldown          SkipReason = "cooldown"
	SkipEnrollmentCeiling SkipReason = "enrollment_ceiling"
	// SkipInactiveTarget: the target is inactive, archived or never published.
	SkipInactiveTarget SkipReason = "inactive_target"
	// SkipDateTrigger: the target's live version has a date Trigger, which only its occurrences enroll.
	SkipDateTrigger SkipReason = "date_trigger"
)

// The reasons an occurrence of a date Trigger is skipped as an entry: it is not decided, and a later
// write may still enroll it (ADR 0132). Only a skipped entry keeps them; no Step is skipped for one.
const (
	// SkipMissed: the scheduler reached the occurrence 24 hours late or more while its date was
	// written by its moment.
	SkipMissed SkipReason = "missed"
	// SkipSendLocked: its date was written through an Agent connection without mcp:send.
	SkipSendLocked SkipReason = "send_locked"
)

// The reasons a Set field step is skipped.
const (
	// SkipNoProperty: the copied source lacks the property.
	SkipNoProperty SkipReason = "no_property"
	// SkipTypeMismatch: the field's type does not read the value, a literal included when the field
	// changed type since the version was saved.
	SkipTypeMismatch SkipReason = "type_mismatch"
	// SkipNoField: the field is gone from the catalogue.
	SkipNoField SkipReason = "no_field"
)

// The reasons a Notify step is skipped.
const (
	// SkipNoMembers: every Member it names has left the Workspace.
	SkipNoMembers SkipReason = "no_members"
	// SkipNoSystemSender: the Instance has no outbound mail.
	SkipNoSystemSender SkipReason = "no_system_sender"
	// SkipNotifyCap: the Workspace's hourly cap of Notices was reached.
	SkipNotifyCap SkipReason = "notify_cap"
	// SkipRenderFailed: the text cannot be rendered with this Contact's data.
	SkipRenderFailed SkipReason = "render_failed"
)

// skipOrder is every reason: the send reasons first, in skipreason's order.
var skipOrder = closedset.Order[SkipReason]{
	SkipSuppressed: 0, SkipUnsubscribedEverything: 1, SkipUnsubscribedSource: 2, SkipControlGroup: 3, SkipNoConfirmation: 4,
	SkipAddressNotVerified: 5, SkipNoDestination: 6, SkipContactErased: 7, SkipNoLocalTime: 8, SkipFrequencyCap: 9,
	SkipNoEnrollmentKey: 10, SkipCycle: 11, SkipActiveEnrollment: 12, SkipOnce: 13, SkipCooldown: 14,
	SkipEnrollmentCeiling: 15, SkipInactiveTarget: 16, SkipDateTrigger: 17,
	SkipNoProperty: 18, SkipTypeMismatch: 19, SkipNoField: 20,
	SkipNoMembers: 21, SkipNoSystemSender: 22, SkipNotifyCap: 23, SkipRenderFailed: 24,
	SkipMissed: 25, SkipSendLocked: 26,
}

// Values is every reason, as an ent enum column takes them.
func (SkipReason) Values() []string { return skipOrder.Values() }

// ListedSkipReason is the reason a read gives for a stored one: r when the closed list names it,
// else nil.
func ListedSkipReason(r *SkipReason) *SkipReason { return skipOrder.Listed(r) }

// Outcome is how an Enrollment left a Step, kept on the Step's record (ADR 0124): done, the Step did
// its work (a send's own result is its Outbound message's; a Wait until that went on at once is done
// too, WentOn saying why); skipped, the Enrollment moved on without it, for a SkipReason; path, a fork
// sent the Enrollment down one of its paths.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new outcome is added by adding
// its constant, then following the lint errors, which name outcomeOrder below among the tables and
// switches that do not list it.
type Outcome string

const (
	OutcomeDone    Outcome = "done"
	OutcomeSkipped Outcome = "skipped"
	OutcomePath    Outcome = "path"
)

// outcomeOrder is every outcome, in the order its column lists them.
var outcomeOrder = closedset.Order[Outcome]{OutcomeDone: 0, OutcomeSkipped: 1, OutcomePath: 2}

// Values is every outcome, as an ent enum column takes them.
func (Outcome) Values() []string { return outcomeOrder.Values() }
