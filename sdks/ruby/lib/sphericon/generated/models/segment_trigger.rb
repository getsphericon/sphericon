# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Trigger that enrolls a Contact when it enters a saved Segment (ADR 0303, ADR 0316). It keeps no copy of the segment: the live version observes the segment version it pinned at Publish, and a draft follows the segment's latest version.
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

        # The segment the trigger observes, by its live reference
        def segment
          @backing_store.get("segment")
        end

        def segment=(value)
          @backing_store.set("segment", value)
        end

        # The number of the segment version the live version pinned at Publish, the one whose condition decides who enters; null in a draft, which follows the latest version. A newer version of the segment than this one is adopted by publishing the draft
        def segment_version
          @backing_store.get("segmentVersion")
        end

        def segment_version=(value)
          @backing_store.set("segmentVersion", value)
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
            "cooldownHours" => ->(n) { @backing_store.set("cooldownHours", n.get_number_value) },
            "entryPolicy" => ->(n) { @backing_store.set("entryPolicy", n.get_enum_value(Sphericon::Generated::Models::EntryPolicy)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::SegmentTriggerKind)) },
            "segment" => ->(n) { @backing_store.set("segment", n.get_object_value(->(pn) { Sphericon::Generated::Models::SegmentRef.create_from_discriminator_value(pn) })) },
            "segmentVersion" => ->(n) { @backing_store.set("segmentVersion", n.get_object_value(->(pn) { Sphericon::Generated::Models::VersionNumber.create_from_discriminator_value(pn) })) }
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
          writer.write_object_value("segment", @backing_store.get("segment"))
          writer.write_object_value("segmentVersion", @backing_store.get("segmentVersion"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
