# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SMS's content of a Broadcast (ADR 0078), the same Message content as an SMS step. On create anomitted field takes its default (an empty text, link tracking on); on update an omitted fieldkeeps its value.
      class SmsBroadcastContentInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Channel the content is for: the Broadcast's own, which an update cannot change
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Whether each http(s) link of the text goes out as a short tracked link on the Tracking domain, whose clicks record `message.clicked` (ADR 0083). On when omitted.
        def link_tracking
          @backing_store.get("linkTracking")
        end

        def link_tracking=(value)
          @backing_store.set("linkTracking", value)
        end

        # The text, plain, with Liquid merge tags; nothing is appended to it. Schedule refuses a blank one, and a save one over the part limit, its links counted as short links while `linkTracking` is on.
        def text
          @backing_store.get("text")
        end

        def text=(value)
          @backing_store.set("text", value)
        end

        # Instantiates a new SmsBroadcastContentInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sms_broadcast_content_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SmsBroadcastContentInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::SmsBroadcastContentInputChannel)) },
            "linkTracking" => ->(n) { @backing_store.set("linkTracking", n.get_boolean_value) },
            "text" => ->(n) { @backing_store.set("text", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_boolean_value("linkTracking", @backing_store.get("linkTracking"))
          writer.write_string_value("text", @backing_store.get("text"))
        end
      end
    end
  end
end
