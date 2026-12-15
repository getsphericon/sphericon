# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes SesEventPublishingFormResource, SesSnsFormResource
      class SesFormResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type SesEventPublishingFormResource
        def ses_event_publishing_form_resource
          @backing_store.get("SesEventPublishingFormResource")
        end

        def ses_event_publishing_form_resource=(value)
          @backing_store.set("SesEventPublishingFormResource", value)
        end

        # Composed type representation for type SesSnsFormResource
        def ses_sns_form_resource
          @backing_store.get("SesSnsFormResource")
        end

        def ses_sns_form_resource=(value)
          @backing_store.set("SesSnsFormResource", value)
        end

        # Instantiates a new SesFormResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a ses_form_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = SesFormResource.new
          mapping_value = parse_node.get_child_node("form")&.get_string_value
          if mapping_value&.downcase == "eventPublishing".downcase
            result.ses_event_publishing_form_resource = Sphericon::Generated::Models::SesEventPublishingFormResource.new
          elsif mapping_value&.downcase == "sns".downcase
            result.ses_sns_form_resource = Sphericon::Generated::Models::SesSnsFormResource.new
          else
            result.ses_event_publishing_form_resource = Sphericon::Generated::Models::SesEventPublishingFormResource.new
            result.ses_sns_form_resource = Sphericon::Generated::Models::SesSnsFormResource.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("SesEventPublishingFormResource"), @backing_store.get("SesSnsFormResource")) if @backing_store.get("SesEventPublishingFormResource") || @backing_store.get("SesSnsFormResource")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("SesEventPublishingFormResource"), @backing_store.get("SesSnsFormResource")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
