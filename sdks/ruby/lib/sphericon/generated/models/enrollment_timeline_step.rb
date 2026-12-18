# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step the Enrollment reached, in the order it reached it.
      class EnrollmentTimelineStep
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

        # The truth of each Branch Condition, keyed by path ID.
        def branch_outcomes
          @backing_store.get("branchOutcomes")
        end

        def branch_outcomes=(value)
          @backing_store.set("branchOutcomes", value)
        end

        # What a Deferral waits for: the send is not consumed and goes through every check again when it is retried
        def deferral_cause
          @backing_store.get("deferralCause")
        end

        def deferral_cause=(value)
          @backing_store.set("deferralCause", value)
        end

        # The deferredSince property
        def deferred_since
          @backing_store.get("deferredSince")
        end

        def deferred_since=(value)
          @backing_store.set("deferredSince", value)
        end

        # The dueAt property
        def due_at
          @backing_store.get("dueAt")
        end

        def due_at=(value)
          @backing_store.set("dueAt", value)
        end

        # What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step's skip reason says why).
        def entry_verdict
          @backing_store.get("entryVerdict")
        end

        def entry_verdict=(value)
          @backing_store.set("entryVerdict", value)
        end

        # Why the Step's message failed, in the provider's or the renderer's words.
        def failure
          @backing_store.get("failure")
        end

        def failure=(value)
          @backing_store.set("failure", value)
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

        # Why an HTTP step failed the Enrollment.
        def http_failure
          @backing_store.get("httpFailure")
        end

        def http_failure=(value)
          @backing_store.set("httpFailure", value)
        end

        # The httpStatus property
        def http_status
          @backing_store.get("httpStatus")
        end

        def http_status=(value)
          @backing_store.set("httpStatus", value)
        end

        # A Step's kind: its `type` in the automation.
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The leftAt property
        def left_at
          @backing_store.get("leftAt")
        end

        def left_at=(value)
          @backing_store.set("leftAt", value)
        end

        # Where a send Step's message is.
        def message_state
          @backing_store.get("messageState")
        end

        def message_state=(value)
          @backing_store.set("messageState", value)
        end

        # The notification property
        def notification
          @backing_store.get("notification")
        end

        def notification=(value)
          @backing_store.set("notification", value)
        end

        # How the Enrollment left the Step; absent while it stands on it.
        def outcome
          @backing_store.get("outcome")
        end

        def outcome=(value)
          @backing_store.set("outcome", value)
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

        # The retryAt property
        def retry_at
          @backing_store.get("retryAt")
        end

        def retry_at=(value)
          @backing_store.set("retryAt", value)
        end

        # Why the Step, or its message, was skipped.
        def skip_reason
          @backing_store.get("skipReason")
        end

        def skip_reason=(value)
          @backing_store.set("skipReason", value)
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

        # Why a Wait until advanced immediately.
        def went_on
          @backing_store.get("wentOn")
        end

        def went_on=(value)
          @backing_store.set("wentOn", value)
        end

        # Instantiates a new EnrollmentTimelineStep and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a enrollment_timeline_step
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EnrollmentTimelineStep.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "branchOutcomes" => ->(n) { @backing_store.set("branchOutcomes", n.get_object_value(->(pn) { Sphericon::Generated::Models::EnrollmentTimelineStepBranchOutcomes.create_from_discriminator_value(pn) })) },
            "deferralCause" => ->(n) { @backing_store.set("deferralCause", n.get_enum_value(Sphericon::Generated::Models::DeferralCause)) },
            "deferredSince" => ->(n) { @backing_store.set("deferredSince", n.get_date_time_value) },
            "dueAt" => ->(n) { @backing_store.set("dueAt", n.get_date_time_value) },
            "entryVerdict" => ->(n) { @backing_store.set("entryVerdict", n.get_enum_value(Sphericon::Generated::Models::EntryVerdict)) },
            "failure" => ->(n) { @backing_store.set("failure", n.get_string_value) },
            "field" => ->(n) { @backing_store.set("field", n.get_string_value) },
            "fieldValue" => ->(n) { @backing_store.set("fieldValue", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "httpFailure" => ->(n) { @backing_store.set("httpFailure", n.get_enum_value(Sphericon::Generated::Models::EnrollmentFailureKind)) },
            "httpStatus" => ->(n) { @backing_store.set("httpStatus", n.get_number_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AutomationStepKind)) },
            "leftAt" => ->(n) { @backing_store.set("leftAt", n.get_date_time_value) },
            "messageState" => ->(n) { @backing_store.set("messageState", n.get_enum_value(Sphericon::Generated::Models::StepMessageState)) },
            "notification" => ->(n) { @backing_store.set("notification", n.get_string_value) },
            "outcome" => ->(n) { @backing_store.set("outcome", n.get_enum_value(Sphericon::Generated::Models::StepOutcome)) },
            "pathId" => ->(n) { @backing_store.set("pathId", n.get_guid_value) },
            "reachedAt" => ->(n) { @backing_store.set("reachedAt", n.get_date_time_value) },
            "recipientIds" => ->(n) { @backing_store.set("recipientIds", n.get_collection_of_primitive_values(String)) },
            "retryAt" => ->(n) { @backing_store.set("retryAt", n.get_date_time_value) },
            "skipReason" => ->(n) { @backing_store.set("skipReason", n.get_enum_value(Sphericon::Generated::Models::StepSkipReason)) },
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
          writer.write_enum_value("deferralCause", @backing_store.get("deferralCause"))
          writer.write_date_time_value("deferredSince", @backing_store.get("deferredSince"))
          writer.write_date_time_value("dueAt", @backing_store.get("dueAt"))
          writer.write_enum_value("entryVerdict", @backing_store.get("entryVerdict"))
          writer.write_string_value("failure", @backing_store.get("failure"))
          writer.write_string_value("field", @backing_store.get("field"))
          writer.write_object_value("fieldValue", @backing_store.get("fieldValue"))
          writer.write_enum_value("httpFailure", @backing_store.get("httpFailure"))
          writer.write_number_value("httpStatus", @backing_store.get("httpStatus"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_date_time_value("leftAt", @backing_store.get("leftAt"))
          writer.write_enum_value("messageState", @backing_store.get("messageState"))
          writer.write_string_value("notification", @backing_store.get("notification"))
          writer.write_enum_value("outcome", @backing_store.get("outcome"))
          writer.write_guid_value("pathId", @backing_store.get("pathId"))
          writer.write_date_time_value("reachedAt", @backing_store.get("reachedAt"))
          writer.write_collection_of_primitive_values("recipientIds", @backing_store.get("recipientIds"))
          writer.write_date_time_value("retryAt", @backing_store.get("retryAt"))
          writer.write_enum_value("skipReason", @backing_store.get("skipReason"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_string_value("targetAutomationId", @backing_store.get("targetAutomationId"))
          writer.write_enum_value("wentOn", @backing_store.get("wentOn"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
