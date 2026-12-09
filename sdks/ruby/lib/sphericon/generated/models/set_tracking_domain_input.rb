# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Set the Workspace's Tracking domain
      class SetTrackingDomainInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # A host below a domain of your own, e.g. "t.example.com": never the apex (a CNAME cannot sitthere) nor one of the Instance's own hosts. Stored lower case, IDN as punycode.
        def host
          @backing_store.get("host")
        end

        def host=(value)
          @backing_store.set("host", value)
        end

        # Instantiates a new SetTrackingDomainInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a set_tracking_domain_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SetTrackingDomainInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "host" => ->(n) { @backing_store.set("host", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("host", @backing_store.get("host"))
        end
      end
    end
  end
end
