# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `contact.erased` (ADR 0021): the person's keys, so the receiver erases its own copies
      class ContactErasedWebhookData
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

        # The erased Contact's id, which points at nothing any more; null when no Contact matched
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # SHA-256 (hex) of the lowercased email address; null when there was none
        def email_hash
          @backing_store.get("emailHash")
        end

        def email_hash=(value)
          @backing_store.set("emailHash", value)
        end

        # What the request named the person by
        def identifier_kind
          @backing_store.get("identifierKind")
        end

        def identifier_kind=(value)
          @backing_store.set("identifierKind", value)
        end

        # SHA-256 (hex) of the phone number; null when there was none
        def phone_hash
          @backing_store.get("phoneHash")
        end

        def phone_hash=(value)
          @backing_store.set("phoneHash", value)
        end

        # The User or API token that requested it
        def requester_id
          @backing_store.get("requesterId")
        end

        def requester_id=(value)
          @backing_store.set("requesterId", value)
        end

        # Who requested the Erasure
        def requester_kind
          @backing_store.get("requesterKind")
        end

        def requester_kind=(value)
          @backing_store.set("requesterKind", value)
        end

        # The erased Contact's subject id, or its id when it had none
        def subject_id
          @backing_store.get("subjectId")
        end

        def subject_id=(value)
          @backing_store.set("subjectId", value)
        end

        # The anonymous devices erased with the person, each with the namespace its id is in
        def visitors
          @backing_store.get("visitors")
        end

        def visitors=(value)
          @backing_store.set("visitors", value)
        end

        # Instantiates a new ContactErasedWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_erased_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactErasedWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "emailHash" => ->(n) { @backing_store.set("emailHash", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactErasedWebhookDataEmailHash.create_from_discriminator_value(pn) })) },
            "identifierKind" => ->(n) { @backing_store.set("identifierKind", n.get_enum_value(Sphericon::Generated::Models::ErasureIdentifierKind)) },
            "phoneHash" => ->(n) { @backing_store.set("phoneHash", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactErasedWebhookDataPhoneHash.create_from_discriminator_value(pn) })) },
            "requesterId" => ->(n) { @backing_store.set("requesterId", n.get_string_value) },
            "requesterKind" => ->(n) { @backing_store.set("requesterKind", n.get_enum_value(Sphericon::Generated::Models::ErasureRequesterKind)) },
            "subjectId" => ->(n) { @backing_store.set("subjectId", n.get_string_value) },
            "visitors" => ->(n) { @backing_store.set("visitors", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ErasedVisitor.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_object_value("emailHash", @backing_store.get("emailHash"))
          writer.write_enum_value("identifierKind", @backing_store.get("identifierKind"))
          writer.write_object_value("phoneHash", @backing_store.get("phoneHash"))
          writer.write_string_value("requesterId", @backing_store.get("requesterId"))
          writer.write_enum_value("requesterKind", @backing_store.get("requesterKind"))
          writer.write_string_value("subjectId", @backing_store.get("subjectId"))
          writer.write_collection_of_object_values("visitors", @backing_store.get("visitors"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
