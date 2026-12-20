# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A segment as a use of it names it (ADR 0316): a broadcast's audience or an automation's Segment entry trigger. Read live from the segment, so a rename or a new version shows at once; the use keeps no copy of it
      class SegmentRef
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

        # When the segment was archived; null while it is not. An archived segment cannot be chosen anew, and a use that pinned one of its versions goes on reading it
        def archived_at
          @backing_store.get("archivedAt")
        end

        def archived_at=(value)
          @backing_store.set("archivedAt", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Unique identifier of the segment
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The segment's current name
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The number of the segment's latest version: a use that pinned an older one is behind it
        def version
          @backing_store.get("version")
        end

        def version=(value)
          @backing_store.set("version", value)
        end

        # Instantiates a new SegmentRef and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a segment_ref
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SegmentRef.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "archivedAt" => ->(n) { @backing_store.set("archivedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "version" => ->(n) { @backing_store.set("version", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("archivedAt", @backing_store.get("archivedAt"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_number_value("version", @backing_store.get("version"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
