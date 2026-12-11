# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SES config without the secret access key
      class SesConfig
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # Last 4 chars of the access key id, for recognition
        def access_key_id_last4
          @backing_store.get("accessKeyIdLast4")
        end

        def access_key_id_last4=(value)
          @backing_store.set("accessKeyIdLast4", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The SES configuration set every send names; empty when sends go through the account's default pool
        def configuration_set
          @backing_store.get("configurationSet")
        end

        def configuration_set=(value)
          @backing_store.set("configurationSet", value)
        end

        # True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer
        def configuration_set_missing
          @backing_store.get("configurationSetMissing")
        end

        def configuration_set_missing=(value)
          @backing_store.set("configurationSetMissing", value)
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

        # The region property
        def region
          @backing_store.get("region")
        end

        def region=(value)
          @backing_store.set("region", value)
        end

        # Instantiates a new SesConfig and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a ses_config
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SesConfig.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "accessKeyIdLast4" => ->(n) { @backing_store.set("accessKeyIdLast4", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesConfigAccessKeyIdLast4.create_from_discriminator_value(pn) })) },
            "configurationSet" => ->(n) { @backing_store.set("configurationSet", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesConfigurationSetName.create_from_discriminator_value(pn) })) },
            "configurationSetMissing" => ->(n) { @backing_store.set("configurationSetMissing", n.get_boolean_value) },
            "endpoint" => ->(n) { @backing_store.set("endpoint", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesConfigEndpoint.create_from_discriminator_value(pn) })) },
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "fromName" => ->(n) { @backing_store.set("fromName", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesConfigFromName.create_from_discriminator_value(pn) })) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::SesConfigKind)) },
            "region" => ->(n) { @backing_store.set("region", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("accessKeyIdLast4", @backing_store.get("accessKeyIdLast4"))
          writer.write_object_value("configurationSet", @backing_store.get("configurationSet"))
          writer.write_boolean_value("configurationSetMissing", @backing_store.get("configurationSetMissing"))
          writer.write_object_value("endpoint", @backing_store.get("endpoint"))
          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_object_value("fromName", @backing_store.get("fromName"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_string_value("region", @backing_store.get("region"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
