# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One armed use of a segment (ADR 0316): the version it pinned stays its audience until the use is disarmed or adopts a newer one
      class SegmentUse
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

        # The channel of a broadcast; null for an automation and an on-site form
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The id of the broadcast, automation or on-site form, by its kind
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # What kind of use this is: a scheduled or sending `broadcast`, an active `automation` whose live version starts when a contact enters the segment, or a published `onsiteForm` whose audience is in or outside the segment. No other kind is a use
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The name of the broadcast, automation or on-site form
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The number of the segment version the use pinned
        def segment_version
          @backing_store.get("segmentVersion")
        end

        def segment_version=(value)
          @backing_store.set("segmentVersion", value)
        end

        # Instantiates a new SegmentUse and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a segment_use
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SegmentUse.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::BroadcastChannel)) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::UsedByKind)) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "segmentVersion" => ->(n) { @backing_store.set("segmentVersion", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_number_value("segmentVersion", @backing_store.get("segmentVersion"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
