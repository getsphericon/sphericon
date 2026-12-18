# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes CustomerWebhookSelectionInput, InstanceActivityWebhookSelectionInput, OperationalWebhookSelectionInput, SystemWebhookSelectionInput
      class WebhookEventSelectionInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type CustomerWebhookSelectionInput
        def customer_webhook_selection_input
          @backing_store.get("CustomerWebhookSelectionInput")
        end

        def customer_webhook_selection_input=(value)
          @backing_store.set("CustomerWebhookSelectionInput", value)
        end

        # Composed type representation for type InstanceActivityWebhookSelectionInput
        def instance_activity_webhook_selection_input
          @backing_store.get("InstanceActivityWebhookSelectionInput")
        end

        def instance_activity_webhook_selection_input=(value)
          @backing_store.set("InstanceActivityWebhookSelectionInput", value)
        end

        # Composed type representation for type OperationalWebhookSelectionInput
        def operational_webhook_selection_input
          @backing_store.get("OperationalWebhookSelectionInput")
        end

        def operational_webhook_selection_input=(value)
          @backing_store.set("OperationalWebhookSelectionInput", value)
        end

        # Composed type representation for type SystemWebhookSelectionInput
        def system_webhook_selection_input
          @backing_store.get("SystemWebhookSelectionInput")
        end

        def system_webhook_selection_input=(value)
          @backing_store.set("SystemWebhookSelectionInput", value)
        end

        # Instantiates a new WebhookEventSelectionInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a webhook_event_selection_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = WebhookEventSelectionInput.new
          mapping_value = parse_node.get_child_node("kind")&.get_string_value
          if mapping_value&.downcase == "customer".downcase
            result.customer_webhook_selection_input = Sphericon::Generated::Models::CustomerWebhookSelectionInput.new
          elsif mapping_value&.downcase == "instanceActivity".downcase
            result.instance_activity_webhook_selection_input = Sphericon::Generated::Models::InstanceActivityWebhookSelectionInput.new
          elsif mapping_value&.downcase == "operational".downcase
            result.operational_webhook_selection_input = Sphericon::Generated::Models::OperationalWebhookSelectionInput.new
          elsif mapping_value&.downcase == "system".downcase
            result.system_webhook_selection_input = Sphericon::Generated::Models::SystemWebhookSelectionInput.new
          else
            result.customer_webhook_selection_input = Sphericon::Generated::Models::CustomerWebhookSelectionInput.new
            result.instance_activity_webhook_selection_input = Sphericon::Generated::Models::InstanceActivityWebhookSelectionInput.new
            result.operational_webhook_selection_input = Sphericon::Generated::Models::OperationalWebhookSelectionInput.new
            result.system_webhook_selection_input = Sphericon::Generated::Models::SystemWebhookSelectionInput.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("CustomerWebhookSelectionInput"), @backing_store.get("InstanceActivityWebhookSelectionInput"), @backing_store.get("OperationalWebhookSelectionInput"), @backing_store.get("SystemWebhookSelectionInput")) if @backing_store.get("CustomerWebhookSelectionInput") || @backing_store.get("InstanceActivityWebhookSelectionInput") || @backing_store.get("OperationalWebhookSelectionInput") || @backing_store.get("SystemWebhookSelectionInput")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("CustomerWebhookSelectionInput"), @backing_store.get("InstanceActivityWebhookSelectionInput"), @backing_store.get("OperationalWebhookSelectionInput"), @backing_store.get("SystemWebhookSelectionInput")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
