package workspacedeletion

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/adspendentry"
	"github.com/getsphericon/sphericon/ent/adspendload"
	"github.com/getsphericon/sphericon/ent/adspendreading"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/attentionbaseline"
	"github.com/getsphericon/sphericon/ent/attentionitem"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationauthor"
	"github.com/getsphericon/sphericon/ent/automationoccurrencecursor"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/brandkit"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastauthor"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/broadcastseries"
	"github.com/getsphericon/sphericon/ent/broadcastseriesauthor"
	"github.com/getsphericon/sphericon/ent/broadcastseriescursor"
	"github.com/getsphericon/sphericon/ent/broadcastseriesoccurrence"
	"github.com/getsphericon/sphericon/ent/broadcastseriesseenitem"
	"github.com/getsphericon/sphericon/ent/broadcastseriesversion"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/connectionsubscriber"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactdate"
	"github.com/getsphericon/sphericon/ent/contactimport"
	"github.com/getsphericon/sphericon/ent/contactimportchunk"
	"github.com/getsphericon/sphericon/ent/contactimportreportrow"
	"github.com/getsphericon/sphericon/ent/contactsource"
	"github.com/getsphericon/sphericon/ent/controlgroupperiod"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/dealturn"
	"github.com/getsphericon/sphericon/ent/downloadlink"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/emailtemplateauthor"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/eventsourceidentify"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/eventsourcekey"
	"github.com/getsphericon/sphericon/ent/frequencycap"
	"github.com/getsphericon/sphericon/ent/frequencycount"
	"github.com/getsphericon/sphericon/ent/heldorderevent"
	"github.com/getsphericon/sphericon/ent/hold"
	"github.com/getsphericon/sphericon/ent/identitysecret"
	"github.com/getsphericon/sphericon/ent/image"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationlimiter"
	"github.com/getsphericon/sphericon/ent/joindomain"
	"github.com/getsphericon/sphericon/ent/joinlink"
	"github.com/getsphericon/sphericon/ent/knownhost"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/notify"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformauthor"
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	"github.com/getsphericon/sphericon/ent/onsiteformdailystepfigures"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/orderfact"
	"github.com/getsphericon/sphericon/ent/orderfactidentity"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/orderreport"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/provideroauthattempt"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/resultrecount"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/ruleauthor"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/ruleversion"
	"github.com/getsphericon/sphericon/ent/ruleversiontrigger"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/segmentauthor"
	"github.com/getsphericon/sphericon/ent/segmenterasure"
	"github.com/getsphericon/sphericon/ent/segmenterasurecandidate"
	"github.com/getsphericon/sphericon/ent/segmentversion"
	"github.com/getsphericon/sphericon/ent/sendcaplimiter"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/ent/sendingwindow"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/templatehold"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	"github.com/getsphericon/sphericon/ent/topic"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/usage"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// eraseBatch bounds the rows one transaction removes, so a large Workspace never holds a
// long lock and a crash resumes where it stopped.
const eraseBatch = 500

// maxErasePasses bounds the passes eraseWorkspace makes over the steps. Deleting a row can
// write another (an ent hook, the bus), so one pass can leave rows behind; each pass removes
// what the one before it caused, so it settles in a few.
const maxErasePasses = 10

// EraseDue erases every Workspace whose deletion window has passed (workspaces.Module.DueForErase)
// and returns how many it tombstoned. Each Workspace's rows go in batches, each batch in a
// transaction of its own through the event bus, so the ent hooks run (the tracking host change log
// records the released hosts, the workspace feed advances) and a crash resumes on the rows that
// are left. The Images' stored files are deleted by a job queued with their rows (imageStep). The last
// transaction removes the Workspace's jobs from the queue and the OAuth codes that name it, and
// writes the tombstone (workspacesunchecked.Module.TombstoneIn). A Workspace that fails does not
// stop the others; the errors are joined. The scope of each step is built here, after the
// Workspace's row is listed; it has no actor, so the deletes are not audited.
func (m *UseCase) EraseDue(ctx context.Context) (int, error) {
	ids, err := m.workspaces.DueForErase(ctx)
	if err != nil {
		return 0, err
	}
	var errs []error
	erased := 0
	for _, id := range ids {
		tombstoned, err := m.eraseWorkspace(ctx, id)
		if err != nil {
			errs = append(errs, fmt.Errorf("erase workspace %d: %w", id, err))
			continue
		}
		if tombstoned {
			erased++
		}
	}
	return erased, errors.Join(errs...)
}

// eraseWorkspace removes the Workspace's rows, then its jobs, then writes the tombstone, and
// reports whether it wrote it. The tombstone keeps the window itself, on the clock DueForErase
// listed it by (workspacesunchecked.Module.TombstoneIn): a row past its window stays past it, and
// the restore is refused once the window has passed, so nothing moves a listed row back to active. A Workspace no longer pending deletion when the tombstone is written (erased already)
// is the tombstone's no-op: nothing is tombstoned, and the purge of its jobs and OAuth codes,
// of a Workspace whose rows are gone, commits.
//
// The jobs go in the last transaction, after every pass has settled: river's job table keeps a
// job's args, which carry the Workspace's personal data (an event's envelope, a webhook's body),
// for days after it ran, and a job that waits still runs. The erase queues no job of the Workspace (its
// steps publish nothing and no hook of theirs or of the tombstone queues one),
// so nothing it does queues one after the purge; the image files' deletion is queued by the batches
// before it, names no Workspace, and so is not purged. A job running meanwhile is left to finish, and
// the job runner cancels any job of the Workspace that starts after the tombstone
// (events.Bus.PurgeWorkspaceJobsIn says what is left). The purge runs before workspacesunchecked.Module.TombstoneIn, whose feed hook
// holds the feed's Instance-wide lock to the commit, so the deletes never hold up another
// Workspace's change.
func (m *UseCase) eraseWorkspace(ctx context.Context, id int64) (bool, error) {
	// The Analytics store drops the Workspace's file whole: the rows deleted record no removal each.
	ctx = m.analytics.ForWorkspaceErasure(ctx)
	// Rerun every step until a whole pass finds nothing to remove: a row written while
	// another kind was being deleted is then removed too, before the tombstone is made.
	settled := false
	for pass := 0; pass < maxErasePasses && !settled; pass++ {
		removed, err := m.erasePass(ctx, id)
		if err != nil {
			return false, err
		}
		settled = removed == 0
	}
	if !settled {
		return false, fmt.Errorf("rows are still being written after %d passes", maxErasePasses)
	}
	var erased bool
	err := m.bus.WithinWorkspacePurgeTx(ctx, func(tx *ent.Client) error {
		if err := m.bus.PurgeWorkspaceJobsIn(ctx, tx, id); err != nil {
			return err
		}
		var err error
		erased, err = m.unchecked.TombstoneIn(ctx, tx, id)
		if err != nil || !erased {
			return err
		}
		// The removal the Analytics store applies to its copy of the Workspace (ADR 0432), in the
		// transaction that tombstones it.
		return m.analytics.RecordWorkspace(ctx, scoped.New(tx, id))
	})
	return erased, err
}

// erasePass runs every step once, each in batches, and returns how many rows it removed.
func (m *UseCase) erasePass(ctx context.Context, id int64) (int, error) {
	// The bus's journal also holds Instance facts, so it has no required Workspace mixin
	// or scoped table wrapper. Its owner drains this Workspace's history in bounded transactions.
	total, err := drain.Batches(eraseBatch, func() (int, error) {
		return m.bus.EraseWorkspaceJournalBatch(ctx, scoped.New(m.client, id), eraseBatch)
	})
	if err != nil {
		return total, err
	}
	for _, step := range m.eraseSteps() {
		removed, err := drain.Batches(eraseBatch, func() (int, error) {
			removed := 0
			err := m.bus.WithinScopedTx(ctx, scoped.New(m.client, id), func(s *scoped.Scoped) error {
				rows, err := step.ids(ctx, s, eraseBatch)
				if err != nil || len(rows) == 0 {
					return err
				}
				removed = len(rows)
				return step.remove(ctx, s, rows)
			})
			return removed, err
		})
		total += removed
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// eraseStep removes one kind of Workspace-owned row, a batch at a time: ids names up
// to limit of the Workspace's rows, remove deletes those by id and queues the work the commit calls
// for.
type eraseStep struct {
	ids    func(ctx context.Context, s *scoped.Scoped, limit int) ([]int64, error)
	remove func(ctx context.Context, s *scoped.Scoped, ids []int64) error
}

// rowQuery is the scoped Query builder of one entity: the part an erase step needs.
type rowQuery[Q any] interface {
	Limit(limit int) Q
	IDs(ctx context.Context) ([]int64, error)
}

// rowDelete is the scoped delete builder of one entity, whose predicates are P: the part an erase
// step needs.
type rowDelete[D, P any] interface {
	Where(ps ...P) D
	Exec(ctx context.Context) (int, error)
}

// stepOf is the erase step of one entity: table is its scoped wrapper (a method expression such as
// (*scoped.Scoped).Contact), whose Query lists the rows and whose Delete removes the ones idIn names
// (contact.IDIn).
func stepOf[W interface {
	Query() Q
	Delete() D
}, Q rowQuery[Q], D rowDelete[D, P], P any](table func(*scoped.Scoped) W, idIn func(...int64) P) eraseStep {
	return eraseStepOf(func(s *scoped.Scoped) Q { return table(s).Query() }, func(s *scoped.Scoped) D { return table(s).Delete() }, idIn)
}

// keptStepOf is the erase step of a discardable or an archivable entity (ADR 0100): every names
// the query that sees its discarded or archived rows too ((*scoped.RuleScoped).QueryWithDiscarded,
// QueryWithArchived), and purge the delete that removes them all ((*scoped.RuleScoped).Purge).
func keptStepOf[W any, Q rowQuery[Q], D rowDelete[D, P], P any](table func(*scoped.Scoped) W, every func(W) Q, purge func(W) D, idIn func(...int64) P) eraseStep {
	return eraseStepOf(func(s *scoped.Scoped) Q { return every(table(s)) }, func(s *scoped.Scoped) D { return purge(table(s)) }, idIn)
}

func eraseStepOf[Q rowQuery[Q], D rowDelete[D, P], P any](query func(*scoped.Scoped) Q, remove func(*scoped.Scoped) D, idIn func(...int64) P) eraseStep {
	return eraseStep{
		ids: func(ctx context.Context, s *scoped.Scoped, limit int) ([]int64, error) {
			return query(s).Limit(limit).IDs(ctx)
		},
		remove: func(ctx context.Context, s *scoped.Scoped, ids []int64) error {
			_, err := remove(s).Where(idIn(ids...)).Exec(ctx)
			return err
		},
	}
}

// imageStep is the erase step of the Images: the deletion of a batch's stored files is queued
// (images.DeleteFilesArgs) in the transaction that deletes its rows, so it makes no object store
// call under the transaction's locks and runs iff the batch commits. The job treats a file already
// gone as deleted, so it is safe to retry.
func (m *UseCase) imageStep() eraseStep {
	step := stepOf((*scoped.Scoped).Image, image.IDIn)
	removeRows := step.remove
	step.remove = func(ctx context.Context, s *scoped.Scoped, ids []int64) error {
		keys, err := m.images.KeysOf(ctx, s, ids)
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := m.bus.EnqueueIn(ctx, s, images.DeleteFilesArgs{Keys: keys}, nil); err != nil {
				return fmt.Errorf("queue image file deletion: %w", err)
			}
		}
		return removeRows(ctx, s, ids)
	}
	return step
}

// contactStep is the erase step of the Contacts, which counts the rows it deletes as erased by the
// Instance, once their batch committed (ADR 0260).
func contactStep() eraseStep {
	step := stepOf((*scoped.Scoped).Contact, contact.IDIn)
	step.remove = func(ctx context.Context, s *scoped.Scoped, ids []int64) error {
		deleted, err := s.Contact().Delete().Where(contact.IDIn(ids...)).Exec(ctx)
		if err != nil {
			return err
		}
		intakemetrics.ContactWritesIn(ctx, s, deleted, intakemetrics.OpErased, intakemetrics.OriginInstance)
		return nil
	}
	return step
}

// invitationStep is the erase step of the Invitations, which the invitations module takes the
// Workspace out of: one that admits to another Workspace stays.
func (m *UseCase) invitationStep() eraseStep {
	return eraseStep{
		ids: m.invitations.ToEraseIn,
		remove: func(ctx context.Context, s *scoped.Scoped, ids []int64) error {
			return m.invitations.EraseIn(ctx, s, ids)
		},
	}
}

// eraseSteps is every Workspace-owned entity in dependency order (children before the
// rows they reference): the foreign keys are not cascading. A test checks it covers every
// entity of scoped.ScopedEntities. The erase removes the rows itself, whichever module owns the
// table (ADR 0110): no rule of an owner governs the rows of a Workspace past its window. It
// deletes through the client, so the ent hooks run.
func (m *UseCase) eraseSteps() []eraseStep {
	return []eraseStep{
		stepOf((*scoped.Scoped).TrackingAttempt, trackingattempt.IDIn),
		// Before the Results, Contacts, Broadcasts, Automations and versions a credit refers to.
		stepOf((*scoped.Scoped).ResultCredit, resultcredit.IDIn),
		stepOf((*scoped.Scoped).ResultRecount, resultrecount.IDIn),
		stepOf((*scoped.Scoped).AuditEntry, auditentry.IDIn),
		stepOf((*scoped.Scoped).Event, event.IDIn),
		stepOf((*scoped.Scoped).DealTurn, dealturn.IDIn),
		stepOf((*scoped.Scoped).HeldOrderEvent, heldorderevent.IDIn),
		stepOf((*scoped.Scoped).OrderFact, orderfact.IDIn),
		stepOf((*scoped.Scoped).OrderFactIdentity, orderfactidentity.IDIn),
		stepOf((*scoped.Scoped).OrderMovement, ordermovement.IDIn),
		stepOf((*scoped.Scoped).OrderReport, orderreport.IDIn),
		stepOf((*scoped.Scoped).Order, order.IDIn),
		stepOf((*scoped.Scoped).CapturedMessage, capturedmessage.IDIn),
		stepOf((*scoped.Scoped).TestSendReceipt, testsendreceipt.IDIn),
		stepOf((*scoped.Scoped).TrackedLink, trackedlink.IDIn),
		stepOf((*scoped.Scoped).FrequencyCount, frequencycount.IDIn),
		stepOf((*scoped.Scoped).OutboundMessage, outboundmessage.IDIn),
		stepOf((*scoped.Scoped).TemplateHold, templatehold.IDIn),
		stepOf((*scoped.Scoped).BroadcastRecipient, broadcastrecipient.IDIn),
		stepOf((*scoped.Scoped).BroadcastAuthor, broadcastauthor.IDIn),
		// Before the Broadcasts that are their issues, and the Segments, Topics and Integrations they name.
		stepOf((*scoped.Scoped).BroadcastSeriesSeenItem, broadcastseriesseenitem.IDIn),
		stepOf((*scoped.Scoped).BroadcastSeriesOccurrence, broadcastseriesoccurrence.IDIn),
		stepOf((*scoped.Scoped).BroadcastSeriesCursor, broadcastseriescursor.IDIn),
		stepOf((*scoped.Scoped).BroadcastSeriesAuthor, broadcastseriesauthor.IDIn),
		stepOf((*scoped.Scoped).BroadcastSeriesVersion, broadcastseriesversion.IDIn),
		keptStepOf((*scoped.Scoped).BroadcastSeries, (*scoped.BroadcastSeriesScoped).QueryWithArchived, (*scoped.BroadcastSeriesScoped).Purge, broadcastseries.IDIn),
		stepOf((*scoped.Scoped).BroadcastVariant, broadcastvariant.IDIn),
		stepOf((*scoped.Scoped).SegmentAuthor, segmentauthor.IDIn),
		// Before the Segment versions they pin. Their lists stay at the platforms (ADR 0402).
		stepOf((*scoped.Scoped).AdAudience, adaudience.IDIn),
		// What a Warehouse feed wrote stays in the customer's database (ADR 0417).
		stepOf((*scoped.Scoped).WarehouseFeedTable, warehousefeedtable.IDIn),
		stepOf((*scoped.Scoped).WarehouseFeed, warehousefeed.IDIn),
		stepOf((*scoped.Scoped).SegmentVersion, segmentversion.IDIn),
		stepOf((*scoped.Scoped).SegmentErasureCandidate, segmenterasurecandidate.IDIn),
		stepOf((*scoped.Scoped).SegmentErasure, segmenterasure.IDIn),
		stepOf((*scoped.Scoped).EmailTemplateAuthor, emailtemplateauthor.IDIn),
		stepOf((*scoped.Scoped).AutomationAuthor, automationauthor.IDIn),
		stepOf((*scoped.Scoped).AutomationSkippedEntry, automationskippedentry.IDIn),
		stepOf((*scoped.Scoped).AutomationOccurrenceCursor, automationoccurrencecursor.IDIn),
		stepOf((*scoped.Scoped).Notify, notify.IDIn),
		stepOf((*scoped.Scoped).OnsiteFormAuthor, onsiteformauthor.IDIn),
		stepOf((*scoped.Scoped).OnsiteFormDailyFigures, onsiteformdailyfigures.IDIn),
		stepOf((*scoped.Scoped).OnsiteFormDailyStepFigures, onsiteformdailystepfigures.IDIn),
		stepOf((*scoped.Scoped).OnsiteFormVersion, onsiteformversion.IDIn),
		keptStepOf((*scoped.Scoped).OnsiteForm, (*scoped.OnsiteFormScoped).QueryWithArchived, (*scoped.OnsiteFormScoped).Purge, onsiteform.IDIn),
		stepOf((*scoped.Scoped).RuleFiring, rulefiring.IDIn),
		stepOf((*scoped.Scoped).RuleAuthor, ruleauthor.IDIn),
		stepOf((*scoped.Scoped).RuleVersionTrigger, ruleversiontrigger.IDIn),
		stepOf((*scoped.Scoped).RuleVersion, ruleversion.IDIn),
		keptStepOf((*scoped.Scoped).Rule, (*scoped.RuleScoped).QueryWithDiscarded, (*scoped.RuleScoped).Purge, rule.IDIn),
		stepOf((*scoped.Scoped).AutomationStepRecord, automationsteprecord.IDIn),
		stepOf((*scoped.Scoped).AutomationRun, automationrun.IDIn),
		stepOf((*scoped.Scoped).AutomationVersion, automationversion.IDIn),
		stepOf((*scoped.Scoped).Visitor, visitor.IDIn),
		stepOf((*scoped.Scoped).EventSourceIdentify, eventsourceidentify.IDIn),
		stepOf((*scoped.Scoped).EventSourceKey, eventsourcekey.IDIn),
		keptStepOf((*scoped.Scoped).EventSourceInput, (*scoped.EventSourceInputScoped).QueryWithArchived, (*scoped.EventSourceInputScoped).Purge, eventsourceinput.IDIn),
		// After the rows that refer to their Event source.
		stepOf((*scoped.Scoped).EventSource, eventsource.IDIn),
		stepOf((*scoped.Scoped).Confirmation, confirmation.IDIn),
		stepOf((*scoped.Scoped).Unsubscribe, unsubscribe.IDIn),
		stepOf((*scoped.Scoped).ConsentStamp, consentstamp.IDIn),
		stepOf((*scoped.Scoped).WhatsAppUserKey, whatsappuserkey.IDIn),
		stepOf((*scoped.Scoped).EngagementTrackingConsent, engagementtrackingconsent.IDIn),
		stepOf((*scoped.Scoped).Suppression, suppression.IDIn),
		stepOf((*scoped.Scoped).Usage, usage.IDIn),
		stepOf((*scoped.Scoped).Hold, hold.IDIn),
		stepOf((*scoped.Scoped).ConnectionLimiter, connectionlimiter.IDIn),
		stepOf((*scoped.Scoped).IntegrationLimiter, integrationlimiter.IDIn),
		stepOf((*scoped.Scoped).ConnectionSubscriber, connectionsubscriber.IDIn),
		stepOf((*scoped.Scoped).ConnectionImportStream, connectionimportstream.IDIn),
		stepOf((*scoped.Scoped).ConnectionSyncRun, connectionsyncrun.IDIn),
		stepOf((*scoped.Scoped).ConnectionTopicSubscription, connectiontopicsubscription.IDIn),
		stepOf((*scoped.Scoped).SendCapLimiter, sendcaplimiter.IDIn),
		stepOf((*scoped.Scoped).FrequencyCap, frequencycap.IDIn),
		stepOf((*scoped.Scoped).SendingWindow, sendingwindow.IDIn),
		stepOf((*scoped.Scoped).ControlGroupPeriod, controlgroupperiod.IDIn),
		stepOf((*scoped.Scoped).AttentionItem, attentionitem.IDIn),
		stepOf((*scoped.Scoped).AttentionBaseline, attentionbaseline.IDIn),
		stepOf((*scoped.Scoped).WebhookEndpoint, webhookendpoint.IDIn),
		stepOf((*scoped.Scoped).IdentitySecret, identitysecret.IDIn),
		// Its part of each Invitation, which may admit to other Workspaces (ADR 0411).
		m.invitationStep(),
		stepOf((*scoped.Scoped).JoinLink, joinlink.IDIn),
		stepOf((*scoped.Scoped).OAuthCode, oauthcode.IDIn),
		stepOf((*scoped.Scoped).APIToken, apitoken.IDIn),
		stepOf((*scoped.Scoped).DownloadLink, downloadlink.IDIn),
		stepOf((*scoped.Scoped).ContactImportChunk, contactimportchunk.IDIn),
		stepOf((*scoped.Scoped).ContactImportReportRow, contactimportreportrow.IDIn),
		stepOf((*scoped.Scoped).ContactImport, contactimport.IDIn),
		// The rows of an entry and of a load before it.
		stepOf((*scoped.Scoped).AdSpend, adspend.IDIn),
		stepOf((*scoped.Scoped).AdSpendEntry, adspendentry.IDIn),
		stepOf((*scoped.Scoped).AdSpendLoad, adspendload.IDIn),
		stepOf((*scoped.Scoped).AdSpendReading, adspendreading.IDIn),
		m.imageStep(),
		// Before the Broadcasts and Automations a Source may name.
		stepOf((*scoped.Scoped).ContactSource, contactsource.IDIn),
		keptStepOf((*scoped.Scoped).Broadcast, (*scoped.BroadcastScoped).QueryWithArchived, (*scoped.BroadcastScoped).Purge, broadcast.IDIn),
		keptStepOf((*scoped.Scoped).Automation, (*scoped.AutomationScoped).QueryWithArchived, (*scoped.AutomationScoped).Purge, automation.IDIn),
		keptStepOf((*scoped.Scoped).Segment, (*scoped.SegmentScoped).QueryWithArchived, (*scoped.SegmentScoped).Purge, segment.IDIn),
		stepOf((*scoped.Scoped).WorkspaceResult, workspaceresult.IDIn),
		// After the Broadcasts and Automations, which belong to a Topic.
		keptStepOf((*scoped.Scoped).Topic, (*scoped.TopicScoped).QueryWithArchived, (*scoped.TopicScoped).Purge, topic.IDIn),
		stepOf((*scoped.Scoped).EmailTemplate, emailtemplate.IDIn),
		stepOf((*scoped.Scoped).BrandKit, brandkit.IDIn),
		stepOf((*scoped.Scoped).ContactDate, contactdate.IDIn),
		contactStep(),
		stepOf((*scoped.Scoped).Tag, tag.IDIn),
		stepOf((*scoped.Scoped).CustomField, customfield.IDIn),
		stepOf((*scoped.Scoped).KnownHost, knownhost.IDIn),
		// The tracking host change log hook records each released host here.
		stepOf((*scoped.Scoped).TrackingDomain, trackingdomain.IDIn),
		keptStepOf((*scoped.Scoped).SendingDomain, (*scoped.SendingDomainScoped).QueryWithDiscarded, (*scoped.SendingDomainScoped).Purge, sendingdomain.IDIn),
		keptStepOf((*scoped.Scoped).Integration, (*scoped.IntegrationScoped).QueryWithDiscarded, (*scoped.IntegrationScoped).Purge, integration.IDIn),
		stepOf((*scoped.Scoped).BusinessEventDelivery, businesseventdelivery.IDIn),
		stepOf((*scoped.Scoped).ProviderOAuthAttempt, provideroauthattempt.IDIn),
		keptStepOf((*scoped.Scoped).Connection, (*scoped.ConnectionScoped).QueryWithDiscarded, (*scoped.ConnectionScoped).Purge, connection.IDIn),
		stepOf((*scoped.Scoped).JoinDomain, joindomain.IDIn),
		// Owner Memberships last: the owner hook advances the feed as they go.
		stepOf((*scoped.Scoped).Membership, membership.IDIn),
	}
}
