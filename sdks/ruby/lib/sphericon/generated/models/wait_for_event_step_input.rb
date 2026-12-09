# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Wait for event, as a request writes it
      class WaitForEventStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # The path taken when what the Step awaits arrives in time
        def arrived
          @backing_store.get("arrived")
        end

        def arrived=(value)
          @backing_store.set("arrived", value)
        end

        # What the Step waits for
        def awaits
          @backing_store.get("awaits")
        end

        def awaits=(value)
          @backing_store.set("awaits", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Step's id; omitted, the Step is given one. A Step saved before keeps its name: send itsid back, since a save that gives a name another Step id of the Automation holds, in anyversion, is refused, naming the Step.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The Step's name, fixed when it is created: a save that renames the Step, or gives two Wait forevent Steps of the Automation the same name, is refused, naming the Step
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The path taken when the timeout passes first
        def timed_out
          @backing_store.get("timedOut")
        end

        def timed_out=(value)
          @backing_store.set("timedOut", value)
        end

        # How long the Step waits, in seconds, as a wait's delay is: at least one
        def timeout_seconds
          @backing_store.get("timeoutSeconds")
        end

        def timeout_seconds=(value)
          @backing_store.set("timeoutSeconds", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened. Publish refuses a Wait for event on a message without it, and a save refuses iton a Wait for event on an Event.
        def unknown
          @backing_store.get("unknown")
        end

        def unknown=(value)
          @backing_store.set("unknown", value)
        end

        # Instantiates a new WaitForEventStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a wait_for_event_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WaitForEventStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "arrived" => ->(n) { @backing_store.set("arrived", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPathInput.create_from_discriminator_value(pn) })) },
            "awaits" => ->(n) { @backing_store.set("awaits", n.get_object_value(->(pn) { Sphericon::Generated::Models::WaitForEventAwaitsInput.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "timedOut" => ->(n) { @backing_store.set("timedOut", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPathInput.create_from_discriminator_value(pn) })) },
            "timeoutSeconds" => ->(n) { @backing_store.set("timeoutSeconds", n.get_number_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::WaitForEventStepInputType)) },
            "unknown" => ->(n) { @backing_store.set("unknown", n.get_object_value(->(pn) { Sphericon::Generated::Models::AutomationPathInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("arrived", @backing_store.get("arrived"))
          writer.write_object_value("awaits", @backing_store.get("awaits"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_object_value("timedOut", @backing_store.get("timedOut"))
          writer.write_number_value("timeoutSeconds", @backing_store.get("timeoutSeconds"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_object_value("unknown", @backing_store.get("unknown"))
        end
      end
    end
  end
end
