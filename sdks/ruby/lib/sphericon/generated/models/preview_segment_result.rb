# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Result of a segment preview
      class PreviewSegmentResult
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

        # Number of contacts matching the condition, before Suppression and Unsubscribe
        def count
          @backing_store.get("count")
        end

        def count=(value)
          @backing_store.set("count", value)
        end

        # Number of matching contacts a Broadcast on the asked Channel would take now: those with aDestination on it that is neither suppressed nor unsubscribed (on Telegram, an eligible Bindingon the routed Integration). The figure Schedule answers too. Absent unless a channel was given.
        def recipients
          @backing_store.get("recipients")
        end

        def recipients=(value)
          @backing_store.set("recipients", value)
        end

        # Number of contacts the condition leaves out because their engagement is unknown: it counts theiropens or clicks, and their Destination on that Channel is not tracked now (its Engagementtracking consent, else the Workspace's default). They match neither the test nor its negation.
        def unknown_engagement
          @backing_store.get("unknownEngagement")
        end

        def unknown_engagement=(value)
          @backing_store.set("unknownEngagement", value)
        end

        # Instantiates a new PreviewSegmentResult and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a preview_segment_result
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PreviewSegmentResult.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "count" => ->(n) { @backing_store.set("count", n.get_number_value) },
            "recipients" => ->(n) { @backing_store.set("recipients", n.get_number_value) },
            "unknownEngagement" => ->(n) { @backing_store.set("unknownEngagement", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("count", @backing_store.get("count"))
          writer.write_number_value("recipients", @backing_store.get("recipients"))
          writer.write_number_value("unknownEngagement", @backing_store.get("unknownEngagement"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
