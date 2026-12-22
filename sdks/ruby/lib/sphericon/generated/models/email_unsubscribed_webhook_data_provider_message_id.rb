# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes EmailUnsubscribedWebhookDataProviderMessageIdMember1, string
      class EmailUnsubscribedWebhookDataProviderMessageId
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type EmailUnsubscribedWebhookDataProviderMessageIdMember1
        def email_unsubscribed_webhook_data_provider_message_id_member1
          @backing_store.get("EmailUnsubscribedWebhookData_providerMessageIdMember1")
        end

        def email_unsubscribed_webhook_data_provider_message_id_member1=(value)
          @backing_store.set("EmailUnsubscribedWebhookData_providerMessageIdMember1", value)
        end

        # Composed type representation for type string
        def string
          @backing_store.get("string")
        end

        def string=(value)
          @backing_store.set("string", value)
        end

        # Instantiates a new EmailUnsubscribedWebhookDataProviderMessageId and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a email_unsubscribed_webhook_data_provider_message_id
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = EmailUnsubscribedWebhookDataProviderMessageId.new
          val_string = parse_node.get_string_value
          if !val_string.nil?
            result.string = val_string
          else
            result.email_unsubscribed_webhook_data_provider_message_id_member1 = Sphericon::Generated::Models::EmailUnsubscribedWebhookDataProviderMessageIdMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("EmailUnsubscribedWebhookData_providerMessageIdMember1")) if @backing_store.get("EmailUnsubscribedWebhookData_providerMessageIdMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("string").nil?
            writer.write_string_value(nil, @backing_store.get("string"))
          else
            composed_values = [@backing_store.get("EmailUnsubscribedWebhookData_providerMessageIdMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
