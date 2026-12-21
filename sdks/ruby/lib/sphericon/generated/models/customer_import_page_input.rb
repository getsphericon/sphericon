# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      class CustomerImportPageInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The pageToken property
        def page_token
          @backing_store.get("pageToken")
        end

        def page_token=(value)
          @backing_store.set("pageToken", value)
        end

        # Named string values declared by the Import stream.
        def parameters
          @backing_store.get("parameters")
        end

        def parameters=(value)
          @backing_store.set("parameters", value)
        end

        # The syncMode property
        def sync_mode
          @backing_store.get("syncMode")
        end

        def sync_mode=(value)
          @backing_store.set("syncMode", value)
        end

        # Instantiates a new CustomerImportPageInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a customer_import_page_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CustomerImportPageInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "pageToken" => ->(n) { @backing_store.set("pageToken", n.get_string_value) },
            "parameters" => ->(n) { @backing_store.set("parameters", n.get_object_value(->(pn) { Sphericon::Generated::Models::ImportStreamParameters.create_from_discriminator_value(pn) })) },
            "syncMode" => ->(n) { @backing_store.set("syncMode", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("pageToken", @backing_store.get("pageToken"))
          writer.write_object_value("parameters", @backing_store.get("parameters"))
          writer.write_string_value("syncMode", @backing_store.get("syncMode"))
        end
      end
    end
  end
end
