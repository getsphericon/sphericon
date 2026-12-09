# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An entry of a contact into an automation that its entry checks refused. Erased with the contact,and never deleted for its age.
      class SkippedEntryResource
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

        # The automation the contact was not enrolled in
        def automation_id
          @backing_store.get("automationId")
        end

        def automation_id=(value)
          @backing_store.set("automationId", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The contact
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # When the entry was skipped
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The source id of the triggering Event (its dedupKey when it had one); absent when a rule'senroll action or a date Trigger's occurrence tried
        def event_source_id
          @backing_store.get("eventSourceId")
        end

        def event_source_id=(value)
          @backing_store.set("eventSourceId", value)
        end

        # The rule firing whose enroll action tried; absent when the automation's trigger did
        def firing_id
          @backing_store.get("firingId")
        end

        def firing_id=(value)
          @backing_store.set("firingId", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the enrollment would have begun: when its Event occurred, or the moment of the dateTrigger's occurrence
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # Why the entry was skipped
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # Instantiates a new SkippedEntryResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a skipped_entry_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SkippedEntryResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automationId" => ->(n) { @backing_store.set("automationId", n.get_string_value) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "eventSourceId" => ->(n) { @backing_store.set("eventSourceId", n.get_string_value) },
            "firingId" => ->(n) { @backing_store.set("firingId", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_date_time_value) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_enum_value(Sphericon::Generated::Models::SkippedEntryReason)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("automationId", @backing_store.get("automationId"))
          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("eventSourceId", @backing_store.get("eventSourceId"))
          writer.write_string_value("firingId", @backing_store.get("firingId"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_date_time_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_enum_value("reason", @backing_store.get("reason"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
