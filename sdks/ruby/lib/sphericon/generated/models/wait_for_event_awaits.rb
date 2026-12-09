# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AwaitedEvent, AwaitedMessage
      class WaitForEventAwaits
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AwaitedEvent
        def awaited_event
          @backing_store.get("AwaitedEvent")
        end

        def awaited_event=(value)
          @backing_store.set("AwaitedEvent", value)
        end

        # Composed type representation for type AwaitedMessage
        def awaited_message
          @backing_store.get("AwaitedMessage")
        end

        def awaited_message=(value)
          @backing_store.set("AwaitedMessage", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Instantiates a new WaitForEventAwaits and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_for_event_awaits
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = WaitForEventAwaits.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "event".downcase
            result.awaited_event = Sphericon::Generated::Models::AwaitedEvent.new
          elsif mapping_value&.downcase == "message".downcase
            result.awaited_message = Sphericon::Generated::Models::AwaitedMessage.new
          else
            result.awaited_event = Sphericon::Generated::Models::AwaitedEvent.new
            result.awaited_message = Sphericon::Generated::Models::AwaitedMessage.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AwaitedEvent"), @backing_store.get("AwaitedMessage")) if @backing_store.get("AwaitedEvent") || @backing_store.get("AwaitedMessage")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AwaitedEvent"), @backing_store.get("AwaitedMessage")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
