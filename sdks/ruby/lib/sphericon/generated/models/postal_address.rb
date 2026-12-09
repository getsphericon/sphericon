# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Workspace’s physical mailing address in the layout of its country (ADR 0183).
      class PostalAddress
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

        # ISO 3166-1 alpha-2 country code
        def country
          @backing_store.get("country")
        end

        def country=(value)
          @backing_store.set("country", value)
        end

        # First address line
        def line1
          @backing_store.get("line1")
        end

        def line1=(value)
          @backing_store.set("line1", value)
        end

        # Second address line
        def line2
          @backing_store.get("line2")
        end

        def line2=(value)
          @backing_store.set("line2", value)
        end

        # Third address line
        def line3
          @backing_store.get("line3")
        end

        def line3=(value)
          @backing_store.set("line3", value)
        end

        # City or town
        def locality
          @backing_store.get("locality")
        end

        def locality=(value)
          @backing_store.set("locality", value)
        end

        # Postal code
        def postal_code
          @backing_store.get("postalCode")
        end

        def postal_code=(value)
          @backing_store.set("postalCode", value)
        end

        # Region code where the country lists regions, otherwise its name
        def region
          @backing_store.get("region")
        end

        def region=(value)
          @backing_store.set("region", value)
        end

        # District or neighborhood
        def sublocality
          @backing_store.get("sublocality")
        end

        def sublocality=(value)
          @backing_store.set("sublocality", value)
        end

        # Instantiates a new PostalAddress and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a postal_address
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PostalAddress.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "country" => ->(n) { @backing_store.set("country", n.get_string_value) },
            "line1" => ->(n) { @backing_store.set("line1", n.get_string_value) },
            "line2" => ->(n) { @backing_store.set("line2", n.get_string_value) },
            "line3" => ->(n) { @backing_store.set("line3", n.get_string_value) },
            "locality" => ->(n) { @backing_store.set("locality", n.get_string_value) },
            "postalCode" => ->(n) { @backing_store.set("postalCode", n.get_string_value) },
            "region" => ->(n) { @backing_store.set("region", n.get_string_value) },
            "sublocality" => ->(n) { @backing_store.set("sublocality", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("country", @backing_store.get("country"))
          writer.write_string_value("line1", @backing_store.get("line1"))
          writer.write_string_value("line2", @backing_store.get("line2"))
          writer.write_string_value("line3", @backing_store.get("line3"))
          writer.write_string_value("locality", @backing_store.get("locality"))
          writer.write_string_value("postalCode", @backing_store.get("postalCode"))
          writer.write_string_value("region", @backing_store.get("region"))
          writer.write_string_value("sublocality", @backing_store.get("sublocality"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
