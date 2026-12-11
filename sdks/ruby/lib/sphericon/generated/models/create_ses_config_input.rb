# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SES credentials as a create writes them: its secrets are required
      class CreateSesConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # The access key ID; an update takes blank as keeping the stored one, a create requires it
        def access_key_id
          @backing_store.get("accessKeyId")
        end

        def access_key_id=(value)
          @backing_store.set("accessKeyId", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account's default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
        def configuration_set
          @backing_store.get("configurationSet")
        end

        def configuration_set=(value)
          @backing_store.set("configurationSet", value)
        end

        # Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
        def endpoint
          @backing_store.get("endpoint")
        end

        def endpoint=(value)
          @backing_store.set("endpoint", value)
        end

        # The from property
        def from
          @backing_store.get("from")
        end

        def from=(value)
          @backing_store.set("from", value)
        end

        # The fromName property
        def from_name
          @backing_store.get("fromName")
        end

        def from_name=(value)
          @backing_store.set("fromName", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The region it sends from
        def region
          @backing_store.get("region")
        end

        def region=(value)
          @backing_store.set("region", value)
        end

        # The secret access key; an update takes blank as keeping the stored one, a create requires it
        def secret_access_key
          @backing_store.get("secretAccessKey")
        end

        def secret_access_key=(value)
          @backing_store.set("secretAccessKey", value)
        end

        # Instantiates a new CreateSesConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_ses_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateSesConfigInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "accessKeyId" => ->(n) { @backing_store.set("accessKeyId", n.get_string_value) },
            "configurationSet" => ->(n) { @backing_store.set("configurationSet", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesConfigurationSetName.create_from_discriminator_value(pn) })) },
            "endpoint" => ->(n) { @backing_store.set("endpoint", n.get_object_value(->(pn) { Sphericon::Generated::Models::CreateSesConfigInputEndpoint.create_from_discriminator_value(pn) })) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "fromName" => ->(n) { @backing_store.set("fromName", n.get_object_value(->(pn) { Sphericon::Generated::Models::CreateSesConfigInputFromName.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::CreateSesConfigInputKind)) },
            "region" => ->(n) { @backing_store.set("region", n.get_string_value) },
            "secretAccessKey" => ->(n) { @backing_store.set("secretAccessKey", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("accessKeyId", @backing_store.get("accessKeyId"))
          writer.write_object_value("configurationSet", @backing_store.get("configurationSet"))
          writer.write_object_value("endpoint", @backing_store.get("endpoint"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_object_value("fromName", @backing_store.get("fromName"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("region", @backing_store.get("region"))
          writer.write_string_value("secretAccessKey", @backing_store.get("secretAccessKey"))
        end
      end
    end
  end
end
