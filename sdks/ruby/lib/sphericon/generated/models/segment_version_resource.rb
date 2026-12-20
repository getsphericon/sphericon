# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One state of a segment's condition (ADR 0316): immutable, numbered from 1 within the segment. Saving a changed condition makes the next one; a rename, an archive and a save that changes nothing make none.
      class SegmentVersionResource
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

        # Who made the version; null for the first version of a segment that existed before versions were kept, and for a version a job made. Both its times are the version's `createdAt`
        def author
          @backing_store.get("author")
        end

        def author=(value)
          @backing_store.set("author", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The condition of this state: the tree of tests
        def condition
          @backing_store.get("condition")
        end

        def condition=(value)
          @backing_store.set("condition", value)
        end

        # When the version was made
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The version's number within its segment: 1 for the first state, then 2, 3
        def number
          @backing_store.get("number")
        end

        def number=(value)
          @backing_store.set("number", value)
        end

        # Instantiates a new SegmentVersionResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a segment_version_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SegmentVersionResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "author" => ->(n) { @backing_store.set("author", n.get_object_value(->(pn) { Sphericon::Generated::Models::Author.create_from_discriminator_value(pn) })) },
            "condition" => ->(n) { @backing_store.set("condition", n.get_object_value(->(pn) { Sphericon::Generated::Models::SegmentCondition.create_from_discriminator_value(pn) })) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "number" => ->(n) { @backing_store.set("number", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("author", @backing_store.get("author"))
          writer.write_object_value("condition", @backing_store.get("condition"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_number_value("number", @backing_store.get("number"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
