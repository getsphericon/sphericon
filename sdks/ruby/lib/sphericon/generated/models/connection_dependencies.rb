# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Dependencies that prevent removal of the Connection.
      class ConnectionDependencies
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

        # An order subscription must be released before the Connection can be removed.
        def order_subscription
          @backing_store.get("orderSubscription")
        end

        def order_subscription=(value)
          @backing_store.set("orderSubscription", value)
        end

        # The senders property
        def senders
          @backing_store.get("senders")
        end

        def senders=(value)
          @backing_store.set("senders", value)
        end

        # Instantiates a new ConnectionDependencies and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_dependencies
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionDependencies.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "orderSubscription" => ->(n) { @backing_store.set("orderSubscription", n.get_boolean_value) },
            "senders" => ->(n) { @backing_store.set("senders", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ConnectionSender.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("orderSubscription", @backing_store.get("orderSubscription"))
          writer.write_collection_of_object_values("senders", @backing_store.get("senders"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
