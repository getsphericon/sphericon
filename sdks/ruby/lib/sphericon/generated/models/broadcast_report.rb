# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Delivery report of a broadcast, per Channel (ADR 0080). A figure the broadcast's Channel doesnot report is null, never zero: Telegram reports no delivered, opened, bounced or complainedcount and so no open rate; SMS reports delivered and undelivered, and no opened, bounced orcomplained count or open rate; only SMS reports undelivered.
      class BroadcastReport
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Messages the provider reported bounced, read from the delivery result stamped on each message; null on a Channel whose provider reports none
        def bounced_count
          @backing_store.get("bouncedCount")
        end

        def bounced_count=(value)
          @backing_store.set("bouncedCount", value)
        end

        # Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
        def cancelled_count
          @backing_store.get("cancelledCount")
        end

        def cancelled_count=(value)
          @backing_store.set("cancelledCount", value)
        end

        # Messages that went through a Test inbox: captured, not delivered; they count as delivered too. Null off email.
        def captured_count
          @backing_store.get("capturedCount")
        end

        def captured_count=(value)
          @backing_store.set("capturedCount", value)
        end

        # Unique clicks ÷ tracked messages sent (0-1)
        def click_rate
          @backing_store.get("clickRate")
        end

        def click_rate=(value)
          @backing_store.set("clickRate", value)
        end

        # Tracked messages that were clicked
        def clicked_count
          @backing_store.get("clickedCount")
        end

        def clicked_count=(value)
          @backing_store.set("clickedCount", value)
        end

        # Messages a recipient complained about, read from the delivery result stamped on each message; null on a Channel whose provider reports none
        def complained_count
          @backing_store.get("complainedCount")
        end

        def complained_count=(value)
          @backing_store.set("complainedCount", value)
        end

        # Messages the provider reported delivered, read from the delivery result stamped on each message; null on a Channel whose provider reports none
        def delivered_count
          @backing_store.get("deliveredCount")
        end

        def delivered_count=(value)
          @backing_store.set("deliveredCount", value)
        end

        # Messages that failed to send
        def failed_count
          @backing_store.get("failedCount")
        end

        def failed_count=(value)
          @backing_store.set("failedCount", value)
        end

        # When the first recipient is due, the first due moment of the broadcast; null unless a local-time broadcast has been frozen
        def first_due_at
          @backing_store.get("firstDueAt")
        end

        def first_due_at=(value)
          @backing_store.set("firstDueAt", value)
        end

        # Why sending is currently held, when it is
        def hold_reason
          @backing_store.get("holdReason")
        end

        def hold_reason=(value)
          @backing_store.set("holdReason", value)
        end

        # When the last recipient is due; null unless a local-time broadcast has been frozen
        def last_due_at
          @backing_store.get("lastDueAt")
        end

        def last_due_at=(value)
          @backing_store.set("lastDueAt", value)
        end

        # Distinct tracked messages opened by a machine; null only on a Channel that does not report opens
        def machine_opened_count
          @backing_store.get("machineOpenedCount")
        end

        def machine_opened_count=(value)
          @backing_store.set("machineOpenedCount", value)
        end

        # The email messages sent, split by the Mailbox provider of their recipient domain (ADR 0185): one row per provider in the table's order, other last, then the row of the domains not yet looked up; the rows add up to the sent, delivered, bounced, complained and clicked counts. Read from the messages at any age (ADR 0215); null off email.
        def mailbox_providers
          @backing_store.get("mailboxProviders")
        end

        def mailbox_providers=(value)
          @backing_store.set("mailboxProviders", value)
        end

        # The pending recipients whose due moment is still ahead; 0 unless the broadcast is sending under a local-time schedule
        def not_yet_due_count
          @backing_store.get("notYetDueCount")
        end

        def not_yet_due_count=(value)
          @backing_store.set("notYetDueCount", value)
        end

        # Unique opens ÷ tracked messages sent (0-1); null on a Channel that reports no opens
        def open_rate
          @backing_store.get("openRate")
        end

        def open_rate=(value)
          @backing_store.set("openRate", value)
        end

        # Tracked messages that were opened; null on a Channel that cannot tell
        def opened_count
          @backing_store.get("openedCount")
        end

        def opened_count=(value)
          @backing_store.set("openedCount", value)
        end

        # Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
        def pending_count
          @backing_store.get("pendingCount")
        end

        def pending_count=(value)
          @backing_store.set("pendingCount", value)
        end

        # Recipients the broadcast targets
        def recipients_total
          @backing_store.get("recipientsTotal")
        end

        def recipients_total=(value)
          @backing_store.set("recipientsTotal", value)
        end

        # Orders credited to the broadcast and their net revenue (ADR 0064)
        def revenue
          @backing_store.get("revenue")
        end

        def revenue=(value)
          @backing_store.set("revenue", value)
        end

        # The broadcast's attributed revenue over its tracked messages (ADR 0191), untracked messages excluded; not revenue per Contact
        def revenue_per_recipient
          @backing_store.get("revenuePerRecipient")
        end

        def revenue_per_recipient=(value)
          @backing_store.set("revenuePerRecipient", value)
        end

        # Where the broadcast is in its sending
        def send_state
          @backing_store.get("sendState")
        end

        def send_state=(value)
          @backing_store.set("sendState", value)
        end

        # Messages handed to the provider
        def sent_count
          @backing_store.get("sentCount")
        end

        def sent_count=(value)
          @backing_store.set("sentCount", value)
        end

        # Messages sent whose Sending window judged them by a single time zone (ADR 0134): the recipient could be in one zone only, so the window held exactly to its hours; null on a Channel with no Sending window
        def single_zone_count
          @backing_store.get("singleZoneCount")
        end

        def single_zone_count=(value)
          @backing_store.set("singleZoneCount", value)
        end

        # The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
        def skipped_by_reason
          @backing_store.get("skippedByReason")
        end

        def skipped_by_reason=(value)
          @backing_store.set("skippedByReason", value)
        end

        # Recipients skipped at send time (no destination any more, unsubscribed or suppressed after planning)
        def skipped_count
          @backing_store.get("skippedCount")
        end

        def skipped_count=(value)
          @backing_store.set("skippedCount", value)
        end

        # Messages handed to the provider whose answer never came (ADR 0245): they may or may not have gone out, and are never sent again. Not in `sentCount`
        def unconfirmed_count
          @backing_store.get("unconfirmedCount")
        end

        def unconfirmed_count=(value)
          @backing_store.set("unconfirmedCount", value)
        end

        # Messages the provider reported undelivered (an SMS the carrier could not deliver), read from the delivery result stamped on each message; null on a Channel whose provider reports none
        def undelivered_count
          @backing_store.get("undeliveredCount")
        end

        def undelivered_count=(value)
          @backing_store.set("undeliveredCount", value)
        end

        # Recipients that unsubscribed via this broadcast
        def unsubscribed_count
          @backing_store.get("unsubscribedCount")
        end

        def unsubscribed_count=(value)
          @backing_store.set("unsubscribedCount", value)
        end

        # Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no open or click figure, and the tracked messages are the sent count less these.
        def untracked_count
          @backing_store.get("untrackedCount")
        end

        def untracked_count=(value)
          @backing_store.set("untrackedCount", value)
        end

        # The pending recipients whose send waits now, by the cause of its latest Deferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero; all zero once the broadcast is no longer sending
        def waiting_by_cause
          @backing_store.get("waitingByCause")
        end

        def waiting_by_cause=(value)
          @backing_store.set("waitingByCause", value)
        end

        # Instantiates a new BroadcastReport and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_report
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BroadcastReport.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bouncedCount" => ->(n) { @backing_store.set("bouncedCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastReportBouncedCount.create_from_discriminator_value(pn) })) },
            "cancelledCount" => ->(n) { @backing_store.set("cancelledCount", n.get_number_value) },
            "capturedCount" => ->(n) { @backing_store.set("capturedCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastReportCapturedCount.create_from_discriminator_value(pn) })) },
            "clickRate" => ->(n) { @backing_store.set("clickRate", n.get_float_value) },
            "clickedCount" => ->(n) { @backing_store.set("clickedCount", n.get_number_value) },
            "complainedCount" => ->(n) { @backing_store.set("complainedCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastReportComplainedCount.create_from_discriminator_value(pn) })) },
            "deliveredCount" => ->(n) { @backing_store.set("deliveredCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastReportDeliveredCount.create_from_discriminator_value(pn) })) },
            "failedCount" => ->(n) { @backing_store.set("failedCount", n.get_number_value) },
            "firstDueAt" => ->(n) { @backing_store.set("firstDueAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "holdReason" => ->(n) { @backing_store.set("holdReason", n.get_enum_value(Sphericon::Generated::Models::HoldReason)) },
            "lastDueAt" => ->(n) { @backing_store.set("lastDueAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "machineOpenedCount" => ->(n) { @backing_store.set("machineOpenedCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "mailboxProviders" => ->(n) { @backing_store.set("mailboxProviders", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::MailboxProviderFigures.create_from_discriminator_value(pn) })) },
            "notYetDueCount" => ->(n) { @backing_store.set("notYetDueCount", n.get_number_value) },
            "openRate" => ->(n) { @backing_store.set("openRate", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenRate.create_from_discriminator_value(pn) })) },
            "openedCount" => ->(n) { @backing_store.set("openedCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::OpenCount.create_from_discriminator_value(pn) })) },
            "pendingCount" => ->(n) { @backing_store.set("pendingCount", n.get_number_value) },
            "recipientsTotal" => ->(n) { @backing_store.set("recipientsTotal", n.get_number_value) },
            "revenue" => ->(n) { @backing_store.set("revenue", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageRevenue.create_from_discriminator_value(pn) })) },
            "revenuePerRecipient" => ->(n) { @backing_store.set("revenuePerRecipient", n.get_object_value(->(pn) { Sphericon::Generated::Models::RevenuePerRecipient.create_from_discriminator_value(pn) })) },
            "sendState" => ->(n) { @backing_store.set("sendState", n.get_enum_value(Sphericon::Generated::Models::BroadcastSendState)) },
            "sentCount" => ->(n) { @backing_store.set("sentCount", n.get_number_value) },
            "singleZoneCount" => ->(n) { @backing_store.set("singleZoneCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastReportSingleZoneCount.create_from_discriminator_value(pn) })) },
            "skippedByReason" => ->(n) { @backing_store.set("skippedByReason", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SkippedReasonCount.create_from_discriminator_value(pn) })) },
            "skippedCount" => ->(n) { @backing_store.set("skippedCount", n.get_number_value) },
            "unconfirmedCount" => ->(n) { @backing_store.set("unconfirmedCount", n.get_number_value) },
            "undeliveredCount" => ->(n) { @backing_store.set("undeliveredCount", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastReportUndeliveredCount.create_from_discriminator_value(pn) })) },
            "unsubscribedCount" => ->(n) { @backing_store.set("unsubscribedCount", n.get_number_value) },
            "untrackedCount" => ->(n) { @backing_store.set("untrackedCount", n.get_number_value) },
            "waitingByCause" => ->(n) { @backing_store.set("waitingByCause", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::DeferralCauseCount.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("bouncedCount", @backing_store.get("bouncedCount"))
          writer.write_number_value("cancelledCount", @backing_store.get("cancelledCount"))
          writer.write_object_value("capturedCount", @backing_store.get("capturedCount"))
          writer.write_float_value("clickRate", @backing_store.get("clickRate"))
          writer.write_number_value("clickedCount", @backing_store.get("clickedCount"))
          writer.write_object_value("complainedCount", @backing_store.get("complainedCount"))
          writer.write_object_value("deliveredCount", @backing_store.get("deliveredCount"))
          writer.write_number_value("failedCount", @backing_store.get("failedCount"))
          writer.write_object_value("firstDueAt", @backing_store.get("firstDueAt"))
          writer.write_enum_value("holdReason", @backing_store.get("holdReason"))
          writer.write_object_value("lastDueAt", @backing_store.get("lastDueAt"))
          writer.write_object_value("machineOpenedCount", @backing_store.get("machineOpenedCount"))
          writer.write_collection_of_object_values("mailboxProviders", @backing_store.get("mailboxProviders"))
          writer.write_number_value("notYetDueCount", @backing_store.get("notYetDueCount"))
          writer.write_object_value("openRate", @backing_store.get("openRate"))
          writer.write_object_value("openedCount", @backing_store.get("openedCount"))
          writer.write_number_value("pendingCount", @backing_store.get("pendingCount"))
          writer.write_number_value("recipientsTotal", @backing_store.get("recipientsTotal"))
          writer.write_object_value("revenue", @backing_store.get("revenue"))
          writer.write_object_value("revenuePerRecipient", @backing_store.get("revenuePerRecipient"))
          writer.write_enum_value("sendState", @backing_store.get("sendState"))
          writer.write_number_value("sentCount", @backing_store.get("sentCount"))
          writer.write_object_value("singleZoneCount", @backing_store.get("singleZoneCount"))
          writer.write_collection_of_object_values("skippedByReason", @backing_store.get("skippedByReason"))
          writer.write_number_value("skippedCount", @backing_store.get("skippedCount"))
          writer.write_number_value("unconfirmedCount", @backing_store.get("unconfirmedCount"))
          writer.write_object_value("undeliveredCount", @backing_store.get("undeliveredCount"))
          writer.write_number_value("unsubscribedCount", @backing_store.get("unsubscribedCount"))
          writer.write_number_value("untrackedCount", @backing_store.get("untrackedCount"))
          writer.write_collection_of_object_values("waitingByCause", @backing_store.get("waitingByCause"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
