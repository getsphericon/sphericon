# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An Automation: an event-triggered, ordered sequence of steps. Edits write a draft beside thelive version, and only publishing (a send-class operation) changes what it does. Createdautomations are always inactive, with the definition as their draft.
      class AutomationResource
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

        # Unpublished changes, the one version above live; null when there are none
        def draft
          @backing_store.get("draft")
        end

        def draft=(value)
          @backing_store.set("draft", value)
        end

        # The enrollments Deactivate ended: those active when it landed, now `exited` (ADR 0212). Answered by Deactivate only.
        def ended
          @backing_store.get("ended")
        end

        def ended=(value)
          @backing_store.set("ended", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # What it does now: the version new enrollments begin on; null until first published
        def live
          @backing_store.get("live")
        end

        def live=(value)
          @backing_store.set("live", value)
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

        # Observation progress and the most recent gap for a live Segment Trigger.
        def segment_observation
          @backing_store.get("segmentObservation")
        end

        def segment_observation=(value)
          @backing_store.set("segmentObservation", value)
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

        # Instantiates a new AutomationResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "activityState" => ->(n) { @backing_store.set("activityState", n.get_enum_value(Sphericon::Generated::Models::AutomationActivityState)) },
            "archivedAt" => ->(n) { @backing_store.set("archivedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "draft" => ->(n) { @backing_store.set("draft", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationVersion.create_from_discriminator_value(pn) })) },
            "ended" => ->(n) { @backing_store.set("ended", n.get_number_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "live" => ->(n) { @backing_store.set("live", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationVersion.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "publicName" => ->(n) { @backing_store.set("publicName", n.get_string_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "segmentObservation" => ->(n) { @backing_store.set("segmentObservation", n.get_object_value(->(pn) { Sphericon::Generated::Models::SegmentObservation.create_from_discriminator_value(pn) })) },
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
          writer.write_object_value("draft", @backing_store.get("draft"))
          writer.write_number_value("ended", @backing_store.get("ended"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("live", @backing_store.get("live"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("publicName", @backing_store.get("publicName"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_object_value("segmentObservation", @backing_store.get("segmentObservation"))
          writer.write_object_value("topicId", @backing_store.get("topicId"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
