# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes CreateSesEventPublishingFormInput, SesSnsFormInput
      class CreateSesFormInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type CreateSesEventPublishingFormInput
        def create_ses_event_publishing_form_input
          @backing_store.get("CreateSesEventPublishingFormInput")
        end

        def create_ses_event_publishing_form_input=(value)
          @backing_store.set("CreateSesEventPublishingFormInput", value)
        end

        # Composed type representation for type SesSnsFormInput
        def ses_sns_form_input
          @backing_store.get("SesSnsFormInput")
        end

        def ses_sns_form_input=(value)
          @backing_store.set("SesSnsFormInput", value)
        end

        # Instantiates a new CreateSesFormInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_ses_form_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = CreateSesFormInput.new
          mapping_value = parse_node.get_child_node("form")&.get_string_value
          if mapping_value&.downcase == "eventPublishing".downcase
            result.create_ses_event_publishing_form_input = Sphericon::Generated::Models::CreateSesEventPublishingFormInput.new
          elsif mapping_value&.downcase == "sns".downcase
            result.ses_sns_form_input = Sphericon::Generated::Models::SesSnsFormInput.new
          else
            result.create_ses_event_publishing_form_input = Sphericon::Generated::Models::CreateSesEventPublishingFormInput.new
            result.ses_sns_form_input = Sphericon::Generated::Models::SesSnsFormInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("CreateSesEventPublishingFormInput"), @backing_store.get("SesSnsFormInput")) if @backing_store.get("CreateSesEventPublishingFormInput") || @backing_store.get("SesSnsFormInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("CreateSesEventPublishingFormInput"), @backing_store.get("SesSnsFormInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
