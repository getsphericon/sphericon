# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An Automation in the list; its get answers the definitions
      class AutomationSummary
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Whether it acts: active enrolls Contacts, inactive enrolls nobody
        def activity_state
          @backing_store.get("activityState")
        end

        def activity_state=(value)
          @backing_store.set("activityState", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # When the automation was archived; null while it is kept
        def archived_at
          @backing_store.get("archivedAt")
        end

        def archived_at=(value)
          @backing_store.set("archivedAt", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # Whether it has unpublished changes
        def has_draft
          @backing_store.get("hasDraft")
        end

        def has_draft=(value)
          @backing_store.set("hasDraft", value)
        end

        # Whether it has a published version
        def has_live
          @backing_store.get("hasLive")
        end

        def has_live=(value)
          @backing_store.set("hasLive", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Automation name
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The name recipients see on their Preference page, or null when unset.
        def public_name
          @backing_store.get("publicName")
        end

        def public_name=(value)
          @backing_store.set("publicName", value)
        end

        # The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag`
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # The topic it belongs to (ADR 0276); null for none. It is fixed once a marketing message of the automation was sent.
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new AutomationSummary and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_summary
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationSummary.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "activityState" => ->(n) { @backing_store.set("activityState", n.get_enum_value(Sphericon::Generated::Models::AutomationActivityState)) },
            "archivedAt" => ->(n) { @backing_store.set("archivedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "hasDraft" => ->(n) { @backing_store.set("hasDraft", n.get_boolean_value) },
            "hasLive" => ->(n) { @backing_store.set("hasLive", n.get_boolean_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "publicName" => ->(n) { @backing_store.set("publicName", n.get_string_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "topicId" => ->(n) { @backing_store.set("topicId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("activityState", @backing_store.get("activityState"))
          writer.write_object_value("archivedAt", @backing_store.get("archivedAt"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_boolean_value("hasDraft", @backing_store.get("hasDraft"))
          writer.write_boolean_value("hasLive", @backing_store.get("hasLive"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("publicName", @backing_store.get("publicName"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_object_value("topicId", @backing_store.get("topicId"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
