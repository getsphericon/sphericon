# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Composed type wrapper for classes boolean, SmsConfirmedWebhookDataLiftedRefusalMember1
      class SmsConfirmedWebhookDataLiftedRefusal
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # Composed type representation for type boolean
        def boolean
          @backing_store.get("boolean")
        end

        def boolean=(value)
          @backing_store.set("boolean", value)
        end

        # Composed type representation for type SmsConfirmedWebhookDataLiftedRefusalMember1
        def sms_confirmed_webhook_data_lifted_refusal_member1
          @backing_store.get("SmsConfirmedWebhookData_liftedRefusalMember1")
        end

        def sms_confirmed_webhook_data_lifted_refusal_member1=(value)
          @backing_store.set("SmsConfirmedWebhookData_liftedRefusalMember1", value)
        end

        # Instantiates a new SmsConfirmedWebhookDataLiftedRefusal and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sms_confirmed_webhook_data_lifted_refusal
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          result = SmsConfirmedWebhookDataLiftedRefusal.new
          val_boolean = parse_node.get_boolean_value
          if !val_boolean.nil?
            result.boolean = val_boolean
          else
            result.sms_confirmed_webhook_data_lifted_refusal_member1 = Sphericon::Generated::Models::SmsConfirmedWebhookDataLiftedRefusalMember1.new
          end
          result
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          return MicrosoftKiotaAbstractions::ParseNodeHelper.merge_deserializers_for_intersection_wrapper(@backing_store.get("SmsConfirmedWebhookData_liftedRefusalMember1")) if @backing_store.get("SmsConfirmedWebhookData_liftedRefusalMember1")

          {}
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          if !@backing_store.get("boolean").nil?
            writer.write_boolean_value(nil, @backing_store.get("boolean"))
          else
            composed_values = [@backing_store.get("SmsConfirmedWebhookData_liftedRefusalMember1")].compact
            writer.write_object_value(nil, *composed_values) unless composed_values.empty?
          end
        end
      end
    end
  end
end
