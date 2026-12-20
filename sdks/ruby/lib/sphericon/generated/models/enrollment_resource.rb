# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One Contact's progress through an Automation. Erased with the Contact.
      class EnrollmentResource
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

        # The Automation the Contact was enrolled in
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # The Events its Wait for event Steps arrived on, by name (ADR 0136): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
        def awaited
          @backing_store.get("awaited")
        end

        def awaited=(value)
          @backing_store.set("awaited", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The enrolled Contact
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # When the Contact was enrolled
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # Id of the Step of its version the Enrollment stands on (ADR 0122): a wait while it waits, the Step it ended on once it ended; absent only for a version of no Steps
        def current_step_id
          @backing_store.get("currentStepId")
        end

        def current_step_id=(value)
          @backing_store.set("currentStepId", value)
        end

        # The Event action that decided the exit or goal, when one did.
        def deciding_action
          @backing_store.get("decidingAction")
        end

        def deciding_action=(value)
          @backing_store.set("decidingAction", value)
        end

        # Why the send of the Step the Enrollment stands on waits: the cause of its latest Deferral; absent whenever `deferredSince` is
        def deferral_cause
          @backing_store.get("deferralCause")
        end

        def deferral_cause=(value)
          @backing_store.set("deferralCause", value)
        end

        # Since when the send of the Step the Enrollment stands on waits: the first Deferral at the Step (ADR 0178); absent once it moves on, and while its send is not deferred
        def deferred_since
          @backing_store.get("deferredSince")
        end

        def deferred_since=(value)
          @backing_store.set("deferredSince", value)
        end

        # When the Enrollment completed, failed, exited or reached its goal.
        def ended_at
          @backing_store.get("endedAt")
        end

        def ended_at=(value)
          @backing_store.set("endedAt", value)
        end

        # Why an exited Enrollment stopped.
        def exit_reason
          @backing_store.get("exitReason")
        end

        def exit_reason=(value)
          @backing_store.set("exitReason", value)
        end

        # Present when the Enrollment failed.
        def failure
          @backing_store.get("failure")
        end

        def failure=(value)
          @backing_store.set("failure", value)
        end

        # The responses its HTTP steps received, by name (ADR 0161): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
        def http
          @backing_store.get("http")
        end

        def http=(value)
          @backing_store.set("http", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The value of the automation's Enrollment key the triggering Event carried, the property'sstring form (ADR 0165); absent for an automation with no key
        def key_value
          @backing_store.get("keyValue")
        end

        def key_value=(value)
          @backing_store.set("keyValue", value)
        end

        # The occurrence of the automation's date Trigger the Enrollment was made for (ADR 0126): whichyear's anniversary, or the once date's one occurrence; absent for an Enrollment an Event or arule's enroll action began
        def occurrence
          @backing_store.get("occurrence")
        end

        def occurrence=(value)
          @backing_store.set("occurrence", value)
        end

        # Which of the contact's enrollments in the automation it is: 1 for the first, plus one for eachafter it, an enrollment that ended as it was made included
        def ordinal
          @backing_store.get("ordinal")
        end

        def ordinal=(value)
          @backing_store.set("ordinal", value)
        end

        # Where the Enrollment is
        def progress_state
          @backing_store.get("progressState")
        end

        def progress_state=(value)
          @backing_store.set("progressState", value)
        end

        # When the wait the Enrollment stands on is due: a wait Step's, computed once when it reached the wait (ADR 0124), or, while the send of its Step is deferred, when the send is tried again (ADR 0178)
        def resume_at
          @backing_store.get("resumeAt")
        end

        def resume_at=(value)
          @backing_store.set("resumeAt", value)
        end

        # The Segment version and observation that started this Enrollment (ADR 0316).
        def segment_entry
          @backing_store.get("segmentEntry")
        end

        def segment_entry=(value)
          @backing_store.set("segmentEntry", value)
        end

        # The Steps the Enrollment reached, in order.
        def timeline
          @backing_store.get("timeline")
        end

        def timeline=(value)
          @backing_store.set("timeline", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new EnrollmentResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a enrollment_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EnrollmentResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_string_value) },
            "awaited" => ->(n) { @backing_store.set("awaited", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::KeptEvent.create_from_discriminator_value(pn) })) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "currentStepId" => ->(n) { @backing_store.set("currentStepId", n.get_guid_value) },
            "decidingAction" => ->(n) { @backing_store.set("decidingAction", n.get_string_value) },
            "deferralCause" => ->(n) { @backing_store.set("deferralCause", n.get_enum_value(Sphericon::Generated::Models::DeferralCause)) },
            "deferredSince" => ->(n) { @backing_store.set("deferredSince", n.get_date_time_value) },
            "endedAt" => ->(n) { @backing_store.set("endedAt", n.get_date_time_value) },
            "exitReason" => ->(n) { @backing_store.set("exitReason", n.get_enum_value(Sphericon::Generated::Models::EnrollmentExitReason)) },
            "failure" => ->(n) { @backing_store.set("failure", n.get_object_value(->(pn) { Sphericon::Generated::Models::EnrollmentFailure.create_from_discriminator_value(pn) })) },
            "http" => ->(n) { @backing_store.set("http", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::KeptResponse.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "keyValue" => ->(n) { @backing_store.set("keyValue", n.get_string_value) },
            "occurrence" => ->(n) { @backing_store.set("occurrence", n.get_object_value(->(pn) { Sphericon::Generated::Models::EnrollmentOccurrence.create_from_discriminator_value(pn) })) },
            "ordinal" => ->(n) { @backing_store.set("ordinal", n.get_number_value) },
            "progressState" => ->(n) { @backing_store.set("progressState", n.get_enum_value(Sphericon::Generated::Models::EnrollmentProgressState)) },
            "resumeAt" => ->(n) { @backing_store.set("resumeAt", n.get_date_time_value) },
            "segmentEntry" => ->(n) { @backing_store.set("segmentEntry", n.get_object_value(->(pn) { Sphericon::Generated::Models::SegmentEnrollmentEntry.create_from_discriminator_value(pn) })) },
            "timeline" => ->(n) { @backing_store.set("timeline", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EnrollmentTimelineStep.create_from_discriminator_value(pn) })) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("automationId", @backing_store.get("automationId"))
          writer.write_collection_of_object_values("awaited", @backing_store.get("awaited"))
          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_guid_value("currentStepId", @backing_store.get("currentStepId"))
          writer.write_string_value("decidingAction", @backing_store.get("decidingAction"))
          writer.write_enum_value("deferralCause", @backing_store.get("deferralCause"))
          writer.write_date_time_value("deferredSince", @backing_store.get("deferredSince"))
          writer.write_date_time_value("endedAt", @backing_store.get("endedAt"))
          writer.write_enum_value("exitReason", @backing_store.get("exitReason"))
          writer.write_object_value("failure", @backing_store.get("failure"))
          writer.write_collection_of_object_values("http", @backing_store.get("http"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("keyValue", @backing_store.get("keyValue"))
          writer.write_object_value("occurrence", @backing_store.get("occurrence"))
          writer.write_number_value("ordinal", @backing_store.get("ordinal"))
          writer.write_enum_value("progressState", @backing_store.get("progressState"))
          writer.write_date_time_value("resumeAt", @backing_store.get("resumeAt"))
          writer.write_object_value("segmentEntry", @backing_store.get("segmentEntry"))
          writer.write_collection_of_object_values("timeline", @backing_store.get("timeline"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
