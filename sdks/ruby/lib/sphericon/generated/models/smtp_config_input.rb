# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SMTP credentials
      class SmtpConfigInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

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

        # The server's host name
        def host
          @backing_store.get("host")
        end

        def host=(value)
          @backing_store.set("host", value)
        end

        # The kind property
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The password property
        def password
          @backing_store.get("password")
        end

        def password=(value)
          @backing_store.set("password", value)
        end

        # The port property
        def port
          @backing_store.get("port")
        end

        def port=(value)
          @backing_store.set("port", value)
        end

        # The username property
        def username
          @backing_store.get("username")
        end

        def username=(value)
          @backing_store.set("username", value)
        end

        # Instantiates a new SmtpConfigInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a smtp_config_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SmtpConfigInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "from" => ->(n) { @backing_store.set("from", n.get_string_value) },
            "fromName" => ->(n) { @backing_store.set("fromName", n.get_object_value(->(pn) { Sphericon::Generated::Models::SmtpConfigInputFromName.create_from_discriminator_value(pn) })) },
            "host" => ->(n) { @backing_store.set("host", n.get_string_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::SmtpConfigInputKind)) },
            "password" => ->(n) { @backing_store.set("password", n.get_object_value(->(pn) { Sphericon::Generated::Models::SmtpConfigInputPassword.create_from_discriminator_value(pn) })) },
            "port" => ->(n) { @backing_store.set("port", n.get_number_value) },
            "username" => ->(n) { @backing_store.set("username", n.get_object_value(->(pn) { Sphericon::Generated::Models::SmtpConfigInputUsername.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("from", @backing_store.get("from"))
          writer.write_object_value("fromName", @backing_store.get("fromName"))
          writer.write_string_value("host", @backing_store.get("host"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("password", @backing_store.get("password"))
          writer.write_number_value("port", @backing_store.get("port"))
          writer.write_object_value("username", @backing_store.get("username"))
        end
      end
    end
  end
end
