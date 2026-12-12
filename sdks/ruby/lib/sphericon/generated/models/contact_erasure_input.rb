# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Contact an Erasure names: exactly one of `id`, `email` or `visitorId`.
      class ContactErasureInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The email address to erase (also anonymizes delivery records to an address that never had a contact)
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The contact's id
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The anonymous visitor id to erase: an anonymous visitor and its events
        def visitor_id
          @backing_store.get("visitorId")
        end

        def visitor_id=(value)
          @backing_store.set("visitorId", value)
        end

        # Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
        def visitor_namespace
          @backing_store.get("visitorNamespace")
        end

        def visitor_namespace=(value)
          @backing_store.set("visitorNamespace", value)
        end

        # Instantiates a new ContactErasureInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_erasure_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactErasureInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "email" => ->(n) { @backing_store.set("email", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "visitorId" => ->(n) { @backing_store.set("visitorId", n.get_string_value) },
            "visitorNamespace" => ->(n) { @backing_store.set("visitorNamespace", n.get_enum_value(Sphericon::Generated::Models::VisitorNamespace)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("email", @backing_store.get("email"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("visitorId", @backing_store.get("visitorId"))
          writer.write_enum_value("visitorNamespace", @backing_store.get("visitorNamespace"))
        end
      end
    end
  end
end
