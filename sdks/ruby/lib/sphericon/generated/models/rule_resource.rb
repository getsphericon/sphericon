# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Rule: a stateless reaction to an Event. When any of its Trigger events is recorded for aContact and its condition holds, its Actions run at once, in order. Its definition is versioned(ADR 0065): an edit writes the draft, and publishing, a separate send-class operation, makes itlive. Created Rules are inactive.
      class RuleResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # When the Rule last became active by Publish. It acts only on Events recorded after it.
        def activated_at
          @backing_store.get("activatedAt")
        end

        def activated_at=(value)
          @backing_store.set("activatedAt", value)
        end

        # Whether it acts: active reacts to Events, inactive acts on nothing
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

        # Stores model information.
        attr_accessor :backing_store

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept.
        def discarded_at
          @backing_store.get("discardedAt")
        end

        def discarded_at=(value)
          @backing_store.set("discardedAt", value)
        end

        # Unpublished changes, the one version above live; null when there are none
        def draft
          @backing_store.get("draft")
        end

        def draft=(value)
          @backing_store.set("draft", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # What the Rule does now; null until it is first published
        def live
          @backing_store.get("live")
        end

        def live=(value)
          @backing_store.set("live", value)
        end

        # Rule name
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag`
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new RuleResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a rule_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          RuleResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "activatedAt" => ->(n) { @backing_store.set("activatedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "activityState" => ->(n) { @backing_store.set("activityState", n.get_enum_value(Sphericon::Generated::Models::RuleActivityState)) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "discardedAt" => ->(n) { @backing_store.set("discardedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "draft" => ->(n) { @backing_store.set("draft", n.get_object_value(->(pn) { Sphericon::Generated::Models::RuleVersion.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "live" => ->(n) { @backing_store.set("live", n.get_object_value(->(pn) { Sphericon::Generated::Models::RuleVersion.create_from_discriminator_value(pn) })) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("activatedAt", @backing_store.get("activatedAt"))
          writer.write_enum_value("activityState", @backing_store.get("activityState"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("discardedAt", @backing_store.get("discardedAt"))
          writer.write_object_value("draft", @backing_store.get("draft"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("live", @backing_store.get("live"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
