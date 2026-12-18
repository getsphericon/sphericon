# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One Step on the previewed path.
      class PathPreviewStep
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

        # The branchOutcomes property
        def branch_outcomes
          @backing_store.get("branchOutcomes")
        end

        def branch_outcomes=(value)
          @backing_store.set("branchOutcomes", value)
        end

        # The dueAt property
        def due_at
          @backing_store.get("dueAt")
        end

        def due_at=(value)
          @backing_store.set("dueAt", value)
        end

        # Why an Enroll, Set field or Notify step would be skipped.
        def effect_reason
          @backing_store.get("effectReason")
        end

        def effect_reason=(value)
          @backing_store.set("effectReason", value)
        end

        # What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step's skip reason says why).
        def entry_verdict
          @backing_store.get("entryVerdict")
        end

        def entry_verdict=(value)
          @backing_store.set("entryVerdict", value)
        end

        # The field property
        def field
          @backing_store.get("field")
        end

        def field=(value)
          @backing_store.set("field", value)
        end

        # A JSON object whose members the contract leaves open: custom field values, event properties,integration params, an audit diff. One named model, so every surface's Go code has one type forit rather than one per field.
        def field_value
          @backing_store.get("fieldValue")
        end

        def field_value=(value)
          @backing_store.set("fieldValue", value)
        end

        # The httpHost property
        def http_host
          @backing_store.get("httpHost")
        end

        def http_host=(value)
          @backing_store.set("httpHost", value)
        end

        # A Step's kind: its `type` in the automation.
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The notification property
        def notification
          @backing_store.get("notification")
        end

        def notification=(value)
          @backing_store.set("notification", value)
        end

        # The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
        def path_id
          @backing_store.get("pathId")
        end

        def path_id=(value)
          @backing_store.set("pathId", value)
        end

        # The reachedAt property
        def reached_at
          @backing_store.get("reachedAt")
        end

        def reached_at=(value)
          @backing_store.set("reachedAt", value)
        end

        # The recipientIds property
        def recipient_ids
          @backing_store.get("recipientIds")
        end

        def recipient_ids=(value)
          @backing_store.set("recipientIds", value)
        end

        # The message and sending verdict a send Step would have.
        def send
          @backing_store.get("send")
        end

        def send=(value)
          @backing_store.set("send", value)
        end

        # The id of a Step or a path: a UUID, kept by every version of the automation. A client mints itwhen it creates the Step or path and sends it back on every save; one sent without an id is givenone. Unique within a version, Steps and paths together.
        def step_id
          @backing_store.get("stepId")
        end

        def step_id=(value)
          @backing_store.set("stepId", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def target_automation_id
          @backing_store.get("targetAutomationId")
        end

        def target_automation_id=(value)
          @backing_store.set("targetAutomationId", value)
        end

        # Why a Wait until went on at once: its moment has passed (`past`), the Contact holds no date in thefield (`no_date`), or the moment lies more than 366 days ahead (`beyond_bound`).
        def went_on
          @backing_store.get("wentOn")
        end

        def went_on=(value)
          @backing_store.set("wentOn", value)
        end

        # Instantiates a new PathPreviewStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a path_preview_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PathPreviewStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "branchOutcomes" => ->(n) { @backing_store.set("branchOutcomes", n.get_object_value(->(pn) { Sphericon::Generated::Models::PathPreviewStepBranchOutcomes.create_from_discriminator_value(pn) })) },
            "dueAt" => ->(n) { @backing_store.set("dueAt", n.get_date_time_value) },
            "effectReason" => ->(n) { @backing_store.set("effectReason", n.get_enum_value(Sphericon::Generated::Models::StepSkipReason)) },
            "entryVerdict" => ->(n) { @backing_store.set("entryVerdict", n.get_enum_value(Sphericon::Generated::Models::EntryVerdict)) },
            "field" => ->(n) { @backing_store.set("field", n.get_string_value) },
            "fieldValue" => ->(n) { @backing_store.set("fieldValue", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "httpHost" => ->(n) { @backing_store.set("httpHost", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AutomationStepKind)) },
            "notification" => ->(n) { @backing_store.set("notification", n.get_string_value) },
            "pathId" => ->(n) { @backing_store.set("pathId", n.get_guid_value) },
            "reachedAt" => ->(n) { @backing_store.set("reachedAt", n.get_date_time_value) },
            "recipientIds" => ->(n) { @backing_store.set("recipientIds", n.get_collection_of_primitive_values(String)) },
            "send" => ->(n) { @backing_store.set("send", n.get_object_value(->(pn) { Sphericon::Generated::Models::PathPreviewSend.create_from_discriminator_value(pn) })) },
            "stepId" => ->(n) { @backing_store.set("stepId", n.get_guid_value) },
            "targetAutomationId" => ->(n) { @backing_store.set("targetAutomationId", n.get_string_value) },
            "wentOn" => ->(n) { @backing_store.set("wentOn", n.get_enum_value(Sphericon::Generated::Models::WaitUntilWentOn)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("branchOutcomes", @backing_store.get("branchOutcomes"))
          writer.write_date_time_value("dueAt", @backing_store.get("dueAt"))
          writer.write_enum_value("effectReason", @backing_store.get("effectReason"))
          writer.write_enum_value("entryVerdict", @backing_store.get("entryVerdict"))
          writer.write_string_value("field", @backing_store.get("field"))
          writer.write_object_value("fieldValue", @backing_store.get("fieldValue"))
          writer.write_string_value("httpHost", @backing_store.get("httpHost"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("notification", @backing_store.get("notification"))
          writer.write_guid_value("pathId", @backing_store.get("pathId"))
          writer.write_date_time_value("reachedAt", @backing_store.get("reachedAt"))
          writer.write_collection_of_primitive_values("recipientIds", @backing_store.get("recipientIds"))
          writer.write_object_value("send", @backing_store.get("send"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_string_value("targetAutomationId", @backing_store.get("targetAutomationId"))
          writer.write_enum_value("wentOn", @backing_store.get("wentOn"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
