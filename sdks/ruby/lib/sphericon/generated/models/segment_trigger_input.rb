# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Select a saved Segment. Saving the same Segment keeps the reviewed copy unless refreshed.
      class SegmentTriggerInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The least time, in whole hours, from the beginning of a contact's previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
        def cooldown_hours
          @backing_store.get("cooldownHours")
        end

        def cooldown_hours=(value)
          @backing_store.set("cooldownHours", value)
        end

        # Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment's beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
        def entry_policy
          @backing_store.get("entryPolicy")
        end

        def entry_policy=(value)
          @backing_store.set("entryPolicy", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Replace the reviewed audience with the Segment's current Condition and source metadata.
        def refresh
          @backing_store.get("refresh")
        end

        def refresh=(value)
          @backing_store.set("refresh", value)
        end

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def segment_id
          @backing_store.get("segmentId")
        end

        def segment_id=(value)
          @backing_store.set("segmentId", value)
        end

        # Instantiates a new SegmentTriggerInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("cooldownHours", 1)
          @backing_store.set("entryPolicy", Sphericon::Generated::Models::EntryPolicy[:Once])
          @backing_store.set("refresh", false)
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a segment_trigger_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SegmentTriggerInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "cooldownHours" => ->(n) { @backing_store.set("cooldownHours", n.get_number_value) },
            "entryPolicy" => ->(n) { @backing_store.set("entryPolicy", n.get_enum_value(Sphericon::Generated::Models::EntryPolicy)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::SegmentTriggerInputKind)) },
            "refresh" => ->(n) { @backing_store.set("refresh", n.get_boolean_value) },
            "segmentId" => ->(n) { @backing_store.set("segmentId", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("cooldownHours", @backing_store.get("cooldownHours"))
          writer.write_enum_value("entryPolicy", @backing_store.get("entryPolicy"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_boolean_value("refresh", @backing_store.get("refresh"))
          writer.write_string_value("segmentId", @backing_store.get("segmentId"))
        end
      end
    end
  end
end
