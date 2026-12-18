# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A reviewed copy of a saved Segment (ADR 0303).
      class SegmentTrigger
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

        # A Segment's Condition: the tree of tests a Contact matches
        def condition
          @backing_store.get("condition")
        end

        def condition=(value)
          @backing_store.set("condition", value)
        end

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

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def segment_id
          @backing_store.get("segmentId")
        end

        def segment_id=(value)
          @backing_store.set("segmentId", value)
        end

        # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
        def segment_name
          @backing_store.get("segmentName")
        end

        def segment_name=(value)
          @backing_store.set("segmentName", value)
        end

        # The revision of a resource a person edits (ADR 0119), starting at 1: every write of what itshows moves it, a background job's record of its own (a delivery failure, a provider's reading)does not.The resource carries the one of the state it shows, and an update names the one it was made on:a stale one is a 409 with code `revision_changed`, and nothing is written.
        def segment_revision
          @backing_store.get("segmentRevision")
        end

        def segment_revision=(value)
          @backing_store.set("segmentRevision", value)
        end

        # Instantiates a new SegmentTrigger and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a segment_trigger
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SegmentTrigger.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "condition" => ->(n) { @backing_store.set("condition", n.get_object_value(->(pn) { Sphericon::Generated::Models::SegmentCondition.create_from_discriminator_value(pn) })) },
            "cooldownHours" => ->(n) { @backing_store.set("cooldownHours", n.get_number_value) },
            "entryPolicy" => ->(n) { @backing_store.set("entryPolicy", n.get_enum_value(Sphericon::Generated::Models::EntryPolicy)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::SegmentTriggerKind)) },
            "segmentId" => ->(n) { @backing_store.set("segmentId", n.get_string_value) },
            "segmentName" => ->(n) { @backing_store.set("segmentName", n.get_string_value) },
            "segmentRevision" => ->(n) { @backing_store.set("segmentRevision", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("condition", @backing_store.get("condition"))
          writer.write_number_value("cooldownHours", @backing_store.get("cooldownHours"))
          writer.write_enum_value("entryPolicy", @backing_store.get("entryPolicy"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("segmentId", @backing_store.get("segmentId"))
          writer.write_string_value("segmentName", @backing_store.get("segmentName"))
          writer.write_number_value("segmentRevision", @backing_store.get("segmentRevision"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
