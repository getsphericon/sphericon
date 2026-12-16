# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Contact's consent on every Channel it has, or had, a Destination on
      class ContactConsent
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

        # Every Automation a Sending source or a message of the read names, by id, so a reader names them without reading each
        def automations
          @backing_store.get("automations")
        end

        def automations=(value)
          @backing_store.set("automations", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Every Broadcast a message of the read names, by id
        def broadcasts
          @backing_store.get("broadcasts")
        end

        def broadcasts=(value)
          @backing_store.set("broadcasts", value)
        end

        # One entry per Channel the Contact has a Destination on, or had one whose consent facts are kept, in the order email, sms, telegram; empty when it has none. An entry of a Channel the Contact has no Destination on now reads `none` with only its history
        def channels
          @backing_store.get("channels")
        end

        def channels=(value)
          @backing_store.set("channels", value)
        end

        # Every Topic a Sending source of the read names, by id, with the name it has now
        def topics
          @backing_store.get("topics")
        end

        def topics=(value)
          @backing_store.set("topics", value)
        end

        # Instantiates a new ContactConsent and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_consent
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactConsent.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "automations" => ->(n) { @backing_store.set("automations", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConsentAutomation.create_from_discriminator_value(pn) })) },
            "broadcasts" => ->(n) { @backing_store.set("broadcasts", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConsentBroadcast.create_from_discriminator_value(pn) })) },
            "channels" => ->(n) { @backing_store.set("channels", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ChannelConsent.create_from_discriminator_value(pn) })) },
            "topics" => ->(n) { @backing_store.set("topics", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConsentTopic.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("automations", @backing_store.get("automations"))
          writer.write_collection_of_object_values("broadcasts", @backing_store.get("broadcasts"))
          writer.write_collection_of_object_values("channels", @backing_store.get("channels"))
          writer.write_collection_of_object_values("topics", @backing_store.get("topics"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
