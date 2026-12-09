# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # An automation's unsubscribes on each Channel it sends on
      class AutomationUnsubscribed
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

        # `email.unsubscribed` Events that name the automation
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # `sms.unsubscribed` Events that name the automation
        def sms
          @backing_store.get("sms")
        end

        def sms=(value)
          @backing_store.set("sms", value)
        end

        # `telegram.unsubscribed` Events that name the automation
        def telegram
          @backing_store.get("telegram")
        end

        def telegram=(value)
          @backing_store.set("telegram", value)
        end

        # Instantiates a new AutomationUnsubscribed and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_unsubscribed
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationUnsubscribed.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "email" => ->(n) { @backing_store.set("email", n.get_number_value) },
            "sms" => ->(n) { @backing_store.set("sms", n.get_number_value) },
            "telegram" => ->(n) { @backing_store.set("telegram", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("email", @backing_store.get("email"))
          writer.write_number_value("sms", @backing_store.get("sms"))
          writer.write_number_value("telegram", @backing_store.get("telegram"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
