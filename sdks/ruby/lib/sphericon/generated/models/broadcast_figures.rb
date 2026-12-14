# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The delivery figures every Channel reports of a broadcast, derived from its recipients and theirmessages: a Broadcast's summary answers them, and each Channel's figures on /site spread them besidethe figures of its own (ADR 0210).
      class BroadcastFigures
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

        # Recipients a Cancel left unsent: no message was created for them (ADR 0150). Zero unless the broadcast is cancelled.
        def cancelled_count
          @backing_store.get("cancelledCount")
        end

        def cancelled_count=(value)
          @backing_store.set("cancelledCount", value)
        end

        # Unique clicks ÷ tracked messages sent (0–1)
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

        # Messages that failed to send
        def failed_count
          @backing_store.get("failedCount")
        end

        def failed_count=(value)
          @backing_store.set("failedCount", value)
        end

        # Send failures ÷ recipients targeted (0–1)
        def failure_rate
          @backing_store.get("failureRate")
        end

        def failure_rate=(value)
          @backing_store.set("failureRate", value)
        end

        # Recipients whose send has not ended yet; none on a cancelled broadcast but a message already handed over
        def pending_count
          @backing_store.get("pendingCount")
        end

        def pending_count=(value)
          @backing_store.set("pendingCount", value)
        end

        # Number of recipients the broadcast targets
        def recipients_total
          @backing_store.get("recipientsTotal")
        end

        def recipients_total=(value)
          @backing_store.set("recipientsTotal", value)
        end

        # Messages successfully handed to the provider
        def sent_count
          @backing_store.get("sentCount")
        end

        def sent_count=(value)
          @backing_store.set("sentCount", value)
        end

        # The skipped recipients by Skipped reason (ADR 0178): every reason of the closed list in its order, one none was skipped for at zero; they add up to `skippedCount`
        def skipped_by_reason
          @backing_store.get("skippedByReason")
        end

        def skipped_by_reason=(value)
          @backing_store.set("skippedByReason", value)
        end

        # Recipients skipped at send time: no destination any more, or an opt-out that landed after planning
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

        # Unsubscribes ÷ messages sent (0–1)
        def unsubscribe_rate
          @backing_store.get("unsubscribeRate")
        end

        def unsubscribe_rate=(value)
          @backing_store.set("unsubscribeRate", value)
        end

        # Recipients that unsubscribed via this broadcast
        def unsubscribed_count
          @backing_store.get("unsubscribedCount")
        end

        def unsubscribed_count=(value)
          @backing_store.set("unsubscribedCount", value)
        end

        # Messages sent that are not tracked: sent untracked, or whose tracking was withdrawn since (ADR 0120). They count in no click figure, and the tracked messages are the sent count less these.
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

        # Instantiates a new BroadcastFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BroadcastFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "cancelledCount" => ->(n) { @backing_store.set("cancelledCount", n.get_number_value) },
            "clickRate" => ->(n) { @backing_store.set("clickRate", n.get_float_value) },
            "clickedCount" => ->(n) { @backing_store.set("clickedCount", n.get_number_value) },
            "failedCount" => ->(n) { @backing_store.set("failedCount", n.get_number_value) },
            "failureRate" => ->(n) { @backing_store.set("failureRate", n.get_float_value) },
            "pendingCount" => ->(n) { @backing_store.set("pendingCount", n.get_number_value) },
            "recipientsTotal" => ->(n) { @backing_store.set("recipientsTotal", n.get_number_value) },
            "sentCount" => ->(n) { @backing_store.set("sentCount", n.get_number_value) },
            "skippedByReason" => ->(n) { @backing_store.set("skippedByReason", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SkippedReasonCount.create_from_discriminator_value(pn) })) },
            "skippedCount" => ->(n) { @backing_store.set("skippedCount", n.get_number_value) },
            "unconfirmedCount" => ->(n) { @backing_store.set("unconfirmedCount", n.get_number_value) },
            "unsubscribeRate" => ->(n) { @backing_store.set("unsubscribeRate", n.get_float_value) },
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

          writer.write_number_value("cancelledCount", @backing_store.get("cancelledCount"))
          writer.write_float_value("clickRate", @backing_store.get("clickRate"))
          writer.write_number_value("clickedCount", @backing_store.get("clickedCount"))
          writer.write_number_value("failedCount", @backing_store.get("failedCount"))
          writer.write_float_value("failureRate", @backing_store.get("failureRate"))
          writer.write_number_value("pendingCount", @backing_store.get("pendingCount"))
          writer.write_number_value("recipientsTotal", @backing_store.get("recipientsTotal"))
          writer.write_number_value("sentCount", @backing_store.get("sentCount"))
          writer.write_collection_of_object_values("skippedByReason", @backing_store.get("skippedByReason"))
          writer.write_number_value("skippedCount", @backing_store.get("skippedCount"))
          writer.write_number_value("unconfirmedCount", @backing_store.get("unconfirmedCount"))
          writer.write_float_value("unsubscribeRate", @backing_store.get("unsubscribeRate"))
          writer.write_number_value("unsubscribedCount", @backing_store.get("unsubscribedCount"))
          writer.write_number_value("untrackedCount", @backing_store.get("untrackedCount"))
          writer.write_collection_of_object_values("waitingByCause", @backing_store.get("waitingByCause"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
