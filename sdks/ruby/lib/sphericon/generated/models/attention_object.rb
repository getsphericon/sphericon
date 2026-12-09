# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes AttentionAutomationObject, AttentionBroadcastObject, AttentionIntegrationObject, AttentionSendingDomainEnvelopeObject, AttentionSendingDomainObject, AttentionWebhookEndpointObject
      class AttentionObject
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Composed type representation for type AttentionAutomationObject
        def attention_automation_object
          @backing_store.get("AttentionAutomationObject")
        end

        def attention_automation_object=(value)
          @backing_store.set("AttentionAutomationObject", value)
        end

        # Composed type representation for type AttentionBroadcastObject
        def attention_broadcast_object
          @backing_store.get("AttentionBroadcastObject")
        end

        def attention_broadcast_object=(value)
          @backing_store.set("AttentionBroadcastObject", value)
        end

        # Composed type representation for type AttentionIntegrationObject
        def attention_integration_object
          @backing_store.get("AttentionIntegrationObject")
        end

        def attention_integration_object=(value)
          @backing_store.set("AttentionIntegrationObject", value)
        end

        # Composed type representation for type AttentionSendingDomainEnvelopeObject
        def attention_sending_domain_envelope_object
          @backing_store.get("AttentionSendingDomainEnvelopeObject")
        end

        def attention_sending_domain_envelope_object=(value)
          @backing_store.set("AttentionSendingDomainEnvelopeObject", value)
        end

        # Composed type representation for type AttentionSendingDomainObject
        def attention_sending_domain_object
          @backing_store.get("AttentionSendingDomainObject")
        end

        def attention_sending_domain_object=(value)
          @backing_store.set("AttentionSendingDomainObject", value)
        end

        # Composed type representation for type AttentionWebhookEndpointObject
        def attention_webhook_endpoint_object
          @backing_store.get("AttentionWebhookEndpointObject")
        end

        def attention_webhook_endpoint_object=(value)
          @backing_store.set("AttentionWebhookEndpointObject", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Instantiates a new AttentionObject and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a attention_object
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = AttentionObject.new
          mapping_value = parse_node.get_child_node("type")&.get_string_value
          if mapping_value&.downcase == "automation".downcase
            result.attention_automation_object = Sphericon::Generated::Models::AttentionAutomationObject.new
          elsif mapping_value&.downcase == "broadcast".downcase
            result.attention_broadcast_object = Sphericon::Generated::Models::AttentionBroadcastObject.new
          elsif mapping_value&.downcase == "integration".downcase
            result.attention_integration_object = Sphericon::Generated::Models::AttentionIntegrationObject.new
          elsif mapping_value&.downcase == "sendingDomainEnvelope".downcase
            result.attention_sending_domain_envelope_object = Sphericon::Generated::Models::AttentionSendingDomainEnvelopeObject.new
          elsif mapping_value&.downcase == "sendingDomain".downcase
            result.attention_sending_domain_object = Sphericon::Generated::Models::AttentionSendingDomainObject.new
          elsif mapping_value&.downcase == "webhookEndpoint".downcase
            result.attention_webhook_endpoint_object = Sphericon::Generated::Models::AttentionWebhookEndpointObject.new
          else
            result.attention_automation_object = Sphericon::Generated::Models::AttentionAutomationObject.new
            result.attention_broadcast_object = Sphericon::Generated::Models::AttentionBroadcastObject.new
            result.attention_integration_object = Sphericon::Generated::Models::AttentionIntegrationObject.new
            result.attention_sending_domain_envelope_object = Sphericon::Generated::Models::AttentionSendingDomainEnvelopeObject.new
            result.attention_sending_domain_object = Sphericon::Generated::Models::AttentionSendingDomainObject.new
            result.attention_webhook_endpoint_object = Sphericon::Generated::Models::AttentionWebhookEndpointObject.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("AttentionAutomationObject"), @backing_store.get("AttentionBroadcastObject"), @backing_store.get("AttentionIntegrationObject"), @backing_store.get("AttentionSendingDomainEnvelopeObject"), @backing_store.get("AttentionSendingDomainObject"), @backing_store.get("AttentionWebhookEndpointObject")) if @backing_store.get("AttentionAutomationObject") || @backing_store.get("AttentionBroadcastObject") || @backing_store.get("AttentionIntegrationObject") || @backing_store.get("AttentionSendingDomainEnvelopeObject") || @backing_store.get("AttentionSendingDomainObject") || @backing_store.get("AttentionWebhookEndpointObject")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          composed_values = [@backing_store.get("AttentionAutomationObject"), @backing_store.get("AttentionBroadcastObject"), @backing_store.get("AttentionIntegrationObject"), @backing_store.get("AttentionSendingDomainEnvelopeObject"), @backing_store.get("AttentionSendingDomainObject"), @backing_store.get("AttentionWebhookEndpointObject")].compact
          writer.write_object_value(nil, *composed_values) unless composed_values.empty?
        end
      end
    end
  end
end
