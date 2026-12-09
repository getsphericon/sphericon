# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Who wrote a change to an authored object (ADR 0132)
      class Author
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

        # The client of an Agent connection; absent for any other kind
        def client
          @backing_store.get("client")
        end

        def client=(value)
          @backing_store.set("client", value)
        end

        # The author's first write since the object was last approved, or since it was made for an object never approved (a segment, a template)
        def first_write_at
          @backing_store.get("firstWriteAt")
        end

        def first_write_at=(value)
          @backing_store.set("firstWriteAt", value)
        end

        # What wrote it
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The author's last write
        def last_write_at
          @backing_store.get("lastWriteAt")
        end

        def last_write_at=(value)
          @backing_store.set("lastWriteAt", value)
        end

        # The token: absent for a User in the app
        def token
          @backing_store.get("token")
        end

        def token=(value)
          @backing_store.set("token", value)
        end

        # The User: a User in the app, the User of a Personal token or of an Agent connection; absent for the Workspace's API token
        def user
          @backing_store.get("user")
        end

        def user=(value)
          @backing_store.set("user", value)
        end

        # Instantiates a new Author and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a author
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          Author.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "client" => ->(n) { @backing_store.set("client", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuthorClient.create_from_discriminator_value(pn) })) },
            "firstWriteAt" => ->(n) { @backing_store.set("firstWriteAt", n.get_date_time_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AuthorKind)) },
            "lastWriteAt" => ->(n) { @backing_store.set("lastWriteAt", n.get_date_time_value) },
            "token" => ->(n) { @backing_store.set("token", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuthorToken.create_from_discriminator_value(pn) })) },
            "user" => ->(n) { @backing_store.set("user", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuthorUser.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("client", @backing_store.get("client"))
          writer.write_date_time_value("firstWriteAt", @backing_store.get("firstWriteAt"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_date_time_value("lastWriteAt", @backing_store.get("lastWriteAt"))
          writer.write_object_value("token", @backing_store.get("token"))
          writer.write_object_value("user", @backing_store.get("user"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
