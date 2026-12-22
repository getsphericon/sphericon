# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class EnrollmentExitWebhookData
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

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # The Automation version on which the Enrollment began.
        def automation_version
          @backing_store.get("automationVersion")
        end

        def automation_version=(value)
          @backing_store.set("automationVersion", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # The Event action that decided the exit or goal, when one did.
        def deciding_action
          @backing_store.get("decidingAction")
        end

        def deciding_action=(value)
          @backing_store.set("decidingAction", value)
        end

        # The email property
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # Matches the Enrollment across its beginning and terminal outcome.
        def enrollment_id
          @backing_store.get("enrollmentId")
        end

        def enrollment_id=(value)
          @backing_store.set("enrollmentId", value)
        end

        # What exited an Enrollment before it completed.
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # The last Step reached, when applicable.
        def step_id
          @backing_store.get("stepId")
        end

        def step_id=(value)
          @backing_store.set("stepId", value)
        end

        # Instantiates a new EnrollmentExitWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a enrollment_exit_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EnrollmentExitWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_string_value) },
            "automationVersion" => ->(n) { @backing_store.set("automationVersion", n.get_number_value) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "decidingAction" => ->(n) { @backing_store.set("decidingAction", n.get_string_value) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::EnrollmentExitWebhookDataEmail.create_from_discriminator_value(pn) })) },
            "enrollmentId" => ->(n) { @backing_store.set("enrollmentId", n.get_string_value) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_enum_value(Sphericon::Generated::Models::EnrollmentExitReason)) },
            "stepId" => ->(n) { @backing_store.set("stepId", n.get_guid_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("automationId", @backing_store.get("automationId"))
          writer.write_number_value("automationVersion", @backing_store.get("automationVersion"))
          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_string_value("decidingAction", @backing_store.get("decidingAction"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_string_value("enrollmentId", @backing_store.get("enrollmentId"))
          writer.write_enum_value("reason", @backing_store.get("reason"))
          writer.write_guid_value("stepId", @backing_store.get("stepId"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
