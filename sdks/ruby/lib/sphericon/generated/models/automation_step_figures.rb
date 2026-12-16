# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The messages of one send Step, over every version that had it
      class AutomationStepFigures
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

        # Delivery and engagement on the Step's Channel across its sending versions
        def figures
          @backing_store.get("figures")
        end

        def figures=(value)
          @backing_store.set("figures", value)
        end

        # The revenue of the Orders credited to clicks of the Step's messages over its tracked messages,over every version that had the Step (ADR 0191): every Automation credit names its Step, so theSteps' amounts and tracked messages add up to the automation's `revenuePerRecipient`
        def revenue_per_recipient
          @backing_store.get("revenuePerRecipient")
        end

        def revenue_per_recipient=(value)
          @backing_store.set("revenuePerRecipient", value)
        end

        # Messages the provider accepted
        def sent
          @backing_store.get("sent")
        end

        def sent=(value)
          @backing_store.set("sent", value)
        end

        # Messages sent whose Sending window judged them by a single time zone (ADR 0134): therecipient could be in one zone only. Zero on a Channel with no Sending window.
        def single_zone
          @backing_store.get("singleZone")
        end

        def single_zone=(value)
          @backing_store.set("singleZone", value)
        end

        # Messages skipped: the contact had no address on the step's Channel, had opted out of it, orwas suppressed. The enrollment moved on to the next step.
        def skipped
          @backing_store.get("skipped")
        end

        def skipped=(value)
          @backing_store.set("skipped", value)
        end

        # The skipped messages by Skipped reason (ADR 0178): every reason of the closed list in itsorder, one none was skipped for at zero; they add up to `skipped`
        def skipped_by_reason
          @backing_store.get("skippedByReason")
        end

        def skipped_by_reason=(value)
          @backing_store.set("skippedByReason", value)
        end

        # The Step's id, the same in every version
        def step_id
          @backing_store.get("stepId")
        end

        def step_id=(value)
          @backing_store.set("stepId", value)
        end

        # Messages handed to the provider whose answer never came (ADR 0245): never sent again, and theenrollment moved on to the next step as after a sent one. Not in `sent`
        def unconfirmed
          @backing_store.get("unconfirmed")
        end

        def unconfirmed=(value)
          @backing_store.set("unconfirmed", value)
        end

        # The active enrollments standing on the Step whose send waits now, by the cause of its latestDeferral (ADR 0178): every cause of the closed list in its order, one none waits for at zero
        def waiting_by_cause
          @backing_store.get("waitingByCause")
        end

        def waiting_by_cause=(value)
          @backing_store.set("waitingByCause", value)
        end

        # Instantiates a new AutomationStepFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_step_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationStepFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "figures" => ->(n) { @backing_store.set("figures", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationChannelFigures.create_from_discriminator_value(pn) })) },
            "revenuePerRecipient" => ->(n) { @backing_store.set("revenuePerRecipient", n.get_object_value(->(pn) { Sphericon::Generated::Models::RevenuePerRecipient.create_from_discriminator_value(pn) })) },
            "sent" => ->(n) { @backing_store.set("sent", n.get_number_value) },
            "singleZone" => ->(n) { @backing_store.set("singleZone", n.get_number_value) },
            "skipped" => ->(n) { @backing_store.set("skipped", n.get_number_value) },
            "skippedByReason" => ->(n) { @backing_store.set("skippedByReason", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SkippedReasonCount.create_from_discriminator_value(pn) })) },
            "stepId" => ->(n) { @backing_store.set("stepId", n.get_guid_value) },
            "unconfirmed" => ->(n) { @backing_store.set("unconfirmed", n.get_number_value) },
            "waitingByCause" => ->(n) { @backing_store.set("waitingByCause", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::DeferralCauseCount.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("figures", @backing_store.get("figures"))
          writer.write_object_value("revenuePerRecipient", @backing_store.get("revenuePerRecipient"))
          writer.write_number_value("sent", @backing_store.get("sent"))
          writer.write_number_value("singleZone", @backing_store.get("singleZone"))
          writer.write_number_value("skipped", @backing_store.get("skipped"))
          writer.write_collection_of_object_values("skippedByReason", @backing_store.get("skippedByReason"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_number_value("unconfirmed", @backing_store.get("unconfirmed"))
          writer.write_collection_of_object_values("waitingByCause", @backing_store.get("waitingByCause"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
