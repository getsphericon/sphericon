# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Workspace's sending rules: its Frequency caps and its Sending windows. A new Workspace hasthree marketing texts per 1440 minutes on SMS and an SMS window of 8:00 to 20:00 every day. TheWorkspace answers for its compliance: the app keeps no table of laws, and the defaults are notlegal advice.
      class SendingRules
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

        # The Frequency caps
        def frequency_caps
          @backing_store.get("frequencyCaps")
        end

        def frequency_caps=(value)
          @backing_store.set("frequencyCaps", value)
        end

        # The Sending windows
        def sending_windows
          @backing_store.get("sendingWindows")
        end

        def sending_windows=(value)
          @backing_store.set("sendingWindows", value)
        end

        # Instantiates a new SendingRules and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sending_rules
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendingRules.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "frequencyCaps" => ->(n) { @backing_store.set("frequencyCaps", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::FrequencyCap.create_from_discriminator_value(pn) })) },
            "sendingWindows" => ->(n) { @backing_store.set("sendingWindows", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SendingWindow.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("frequencyCaps", @backing_store.get("frequencyCaps"))
          writer.write_collection_of_object_values("sendingWindows", @backing_store.get("sendingWindows"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
