# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Search the available sender resources on this account.
      class ConnectionOptionsInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Channel whose sender settings declare this option.
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # The upstream settings that determine the available resources.
        def dependencies
          @backing_store.get("dependencies")
        end

        def dependencies=(value)
          @backing_store.set("dependencies", value)
        end

        # The property in the Channel's sender schema that declares the source.
        def field
          @backing_store.get("field")
        end

        def field=(value)
          @backing_store.set("field", value)
        end

        # The pageToken property
        def page_token
          @backing_store.get("pageToken")
        end

        def page_token=(value)
          @backing_store.set("pageToken", value)
        end

        # The search property
        def search
          @backing_store.get("search")
        end

        def search=(value)
          @backing_store.set("search", value)
        end

        # Instantiates a new ConnectionOptionsInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_options_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionOptionsInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::IntegrationChannel)) },
            "dependencies" => ->(n) { @backing_store.set("dependencies", n.get_object_value(->(pn) { Sphericon::Generated::Models::IntegrationOptionDependencies.create_from_discriminator_value(pn) })) },
            "field" => ->(n) { @backing_store.set("field", n.get_string_value) },
            "pageToken" => ->(n) { @backing_store.set("pageToken", n.get_string_value) },
            "search" => ->(n) { @backing_store.set("search", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_object_value("dependencies", @backing_store.get("dependencies"))
          writer.write_string_value("field", @backing_store.get("field"))
          writer.write_string_value("pageToken", @backing_store.get("pageToken"))
          writer.write_string_value("search", @backing_store.get("search"))
        end
      end
    end
  end
end
