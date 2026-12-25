# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Step that POSTs a JSON body to a hook URL, as a request writes it. A secret omitted or blank keeps the stored value of the Step with the same id; a URL with another scheme, host or port asks for the header values and the signing secret again.
      class HttpStepInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The Liquid JSON request body: strings JSON-escaped, up to 64 KiB, must render to valid JSON, also with every tag empty
        def body
          @backing_store.get("body")
        end

        def body=(value)
          @backing_store.set("body", value)
        end

        # Remove the signing secret on save
        def clear_secret
          @backing_store.get("clearSecret")
        end

        def clear_secret=(value)
          @backing_store.set("clearSecret", value)
        end

        # Up to 5 request headers
        def headers
          @backing_store.get("headers")
        end

        def headers=(value)
          @backing_store.set("headers", value)
        end

        # The Step's id; omitted, the Step is given one. Send the id it was read with so the Step keeps its secrets.
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The Step's name, fixed when it is created: later Steps read the response it kept as`http.<name>` (ADR 0161). A save that renames the Step, or gives it a name another HTTP stepor Wait for event of the Automation holds, in any version, is refused, naming the Step.
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # Signing secret, a Standard Webhooks key (base64, optionally prefixed `whsec_`): when set, the request is signed with Standard Webhooks. Omitted or blank, an edited Step keeps the stored secret.
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # The type property
        def type
          @backing_store.get("type")
        end

        def type=(value)
          @backing_store.set("type", value)
        end

        # Hook URL to POST to, trimmed. Omitted or blank, an edited Step keeps the stored URL. Up to 2 KiB, http or https.
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new HttpStepInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a http_step_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          HttpStepInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "body" => ->(n) { @backing_store.set("body", n.get_string_value) },
            "clearSecret" => ->(n) { @backing_store.set("clearSecret", n.get_boolean_value) },
            "headers" => ->(n) { @backing_store.set("headers", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationHttpHeaderInput.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_guid_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) },
            "type" => ->(n) { @backing_store.set("type", n.get_enum_value(Sphericon::Generated::Models::HttpStepInputType)) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("body", @backing_store.get("body"))
          writer.write_boolean_value("clearSecret", @backing_store.get("clearSecret"))
          writer.write_collection_of_object_values("headers", @backing_store.get("headers"))
          writer.write_guid_value("id", @backing_store.get("id"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_string_value("secret", @backing_store.get("secret"))
          writer.write_enum_value("type", @backing_store.get("type"))
          writer.write_string_value("url", @backing_store.get("url"))
        end
      end
    end
  end
end
