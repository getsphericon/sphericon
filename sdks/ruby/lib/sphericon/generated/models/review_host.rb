# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A host a message reaches or an HTTP call is made to, or a link whose host is decided per recipient (ADR 0132)
      class ReviewHost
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

        # The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient
        def host
          @backing_store.get("host")
        end

        def host=(value)
          @backing_store.set("host", value)
        end

        # Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient
        def new
          @backing_store.get("new")
        end

        def new=(value)
          @backing_store.set("new", value)
        end

        # The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # What uses the host: a link, an image, an HTTP call, or several of them
        def uses
          @backing_store.get("uses")
        end

        def uses=(value)
          @backing_store.set("uses", value)
        end

        # Instantiates a new ReviewHost and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a review_host
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ReviewHost.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "host" => ->(n) { @backing_store.set("host", n.get_string_value) },
            "new" => ->(n) { @backing_store.set("new", n.get_boolean_value) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) },
            "uses" => ->(n) { @backing_store.set("uses", n.get_collection_of_enum_values(Sphericon::Generated::Models::HostUse)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("host", @backing_store.get("host"))
          writer.write_boolean_value("new", @backing_store.get("new"))
          writer.write_string_value("url", @backing_store.get("url"))
          writer.write_collection_of_enum_values("uses", @backing_store.get("uses"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
