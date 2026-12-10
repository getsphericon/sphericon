# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One period of an automation's results. Each count is what happened in the period: anenrollment counts as entered on the Report day it began and under its outcome on the Report dayit ended, whenever it began, so an enrollment still running counts as entered only.
      class AutomationPeriodResults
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

        # Mean time in whole seconds from the beginning to the end of the enrollments that ended inthe period, whatever their outcome; null when none ended
        def average_duration_seconds
          @backing_store.get("averageDurationSeconds")
        end

        def average_duration_seconds=(value)
          @backing_store.set("averageDurationSeconds", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Enrollments that walked every step and ended in it
        def completed
          @backing_store.get("completed")
        end

        def completed=(value)
          @backing_store.set("completed", value)
        end

        # Distinct contacts among the enrollments that began in the period: fewer than `entered` when acontact entered more than once
        def contacts
          @backing_store.get("contacts")
        end

        def contacts=(value)
          @backing_store.set("contacts", value)
        end

        # Enrollments that began: their triggering Event occurred in it
        def entered
          @backing_store.get("entered")
        end

        def entered=(value)
          @backing_store.set("entered", value)
        end

        # Enrollments that left early in it: an unsubscribe from the automation or an exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
        def exited
          @backing_store.get("exited")
        end

        def exited=(value)
          @backing_store.set("exited", value)
        end

        # Enrollments that ended in it on a step that failed
        def failed
          @backing_store.get("failed")
        end

        def failed=(value)
          @backing_store.set("failed", value)
        end

        # The period's first Report day, `YYYY-MM-DD` in the Workspace time zone
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # Enrollments that ended in it because their goal event was recorded
        def goal_reached
          @backing_store.get("goalReached")
        end

        def goal_reached=(value)
          @backing_store.set("goalReached", value)
        end

        # The orders credited to the automation that were completed in the period, and the net changeof its revenue in the period: every Movement of a credited Order counts on its own day (ADR 0064)
        def revenue
          @backing_store.get("revenue")
        end

        def revenue=(value)
          @backing_store.set("revenue", value)
        end

        # The period's send cohort (ADR 0191): the revenue credited to clicks of the automation'smessages sent in the period, whenever its Movements are dated, refunds included, over thetracked messages sent in it; untracked messages excluded, not revenue per Contact. It differsfrom `revenue`, which is dated by Movements.
        def revenue_per_recipient
          @backing_store.get("revenuePerRecipient")
        end

        def revenue_per_recipient=(value)
          @backing_store.set("revenuePerRecipient", value)
        end

        # Entries the entry checks refused in the period, by reason (ADR 0127), each on the Report day ofthe moment it would have begun
        def skipped
          @backing_store.get("skipped")
        end

        def skipped=(value)
          @backing_store.set("skipped", value)
        end

        # The period's last Report day, included
        def to
          @backing_store.get("to")
        end

        def to=(value)
          @backing_store.set("to", value)
        end

        # Instantiates a new AutomationPeriodResults and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_period_results
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationPeriodResults.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "averageDurationSeconds" => ->(n) { @backing_store.set("averageDurationSeconds", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPeriodResultsAverageDurationSeconds.create_from_discriminator_value(pn) })) },
            "completed" => ->(n) { @backing_store.set("completed", n.get_number_value) },
            "contacts" => ->(n) { @backing_store.set("contacts", n.get_number_value) },
            "entered" => ->(n) { @backing_store.set("entered", n.get_number_value) },
            "exited" => ->(n) { @backing_store.set("exited", n.get_number_value) },
            "failed" => ->(n) { @backing_store.set("failed", n.get_number_value) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "goalReached" => ->(n) { @backing_store.set("goalReached", n.get_number_value) },
            "revenue" => ->(n) { @backing_store.set("revenue", n.get_object_value(->(pn) { Sphericon::Generated::Models::MessageRevenue.create_from_discriminator_value(pn) })) },
            "revenuePerRecipient" => ->(n) { @backing_store.set("revenuePerRecipient", n.get_object_value(->(pn) { Sphericon::Generated::Models::RevenuePerRecipient.create_from_discriminator_value(pn) })) },
            "skipped" => ->(n) { @backing_store.set("skipped", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationSkippedCounts.create_from_discriminator_value(pn) })) },
            "to" => ->(n) { @backing_store.set("to", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("averageDurationSeconds", @backing_store.get("averageDurationSeconds"))
          writer.write_number_value("completed", @backing_store.get("completed"))
          writer.write_number_value("contacts", @backing_store.get("contacts"))
          writer.write_number_value("entered", @backing_store.get("entered"))
          writer.write_number_value("exited", @backing_store.get("exited"))
          writer.write_number_value("failed", @backing_store.get("failed"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_number_value("goalReached", @backing_store.get("goalReached"))
          writer.write_object_value("revenue", @backing_store.get("revenue"))
          writer.write_object_value("revenuePerRecipient", @backing_store.get("revenuePerRecipient"))
          writer.write_object_value("skipped", @backing_store.get("skipped"))
          writer.write_string_value("to", @backing_store.get("to"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
