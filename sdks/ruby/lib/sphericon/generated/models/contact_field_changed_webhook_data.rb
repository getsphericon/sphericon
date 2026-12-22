# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `contact.field_changed`
      class ContactFieldChangedWebhookData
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

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # The coreField property
        def core_field
          @backing_store.get("coreField")
        end

        def core_field=(value)
          @backing_store.set("coreField", value)
        end

        # The customFieldKey property
        def custom_field_key
          @backing_store.get("customFieldKey")
        end

        def custom_field_key=(value)
          @backing_store.set("customFieldKey", value)
        end

        # The email property
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The fieldKind property
        def field_kind
          @backing_store.get("fieldKind")
        end

        def field_kind=(value)
          @backing_store.set("fieldKind", value)
        end

        # The new typed value of a set operation. Omitted for a clear.
        def new_value
          @backing_store.get("newValue")
        end

        def new_value=(value)
          @backing_store.set("newValue", value)
        end

        # The operation property
        def operation
          @backing_store.get("operation")
        end

        def operation=(value)
          @backing_store.set("operation", value)
        end

        # Instantiates a new ContactFieldChangedWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_field_changed_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactFieldChangedWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "coreField" => ->(n) { @backing_store.set("coreField", n.get_enum_value(Sphericon::Generated::Models::ContactCoreField)) },
            "customFieldKey" => ->(n) { @backing_store.set("customFieldKey", n.get_string_value) },
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactFieldChangedWebhookDataEmail.create_from_discriminator_value(pn) })) },
            "fieldKind" => ->(n) { @backing_store.set("fieldKind", n.get_enum_value(Sphericon::Generated::Models::ContactEventFieldKind)) },
            "newValue" => ->(n) { @backing_store.set("newValue", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactFieldChangedWebhookDataNewValue.create_from_discriminator_value(pn) })) },
            "operation" => ->(n) { @backing_store.set("operation", n.get_enum_value(Sphericon::Generated::Models::ContactFieldOperation)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_enum_value("coreField", @backing_store.get("coreField"))
          writer.write_string_value("customFieldKey", @backing_store.get("customFieldKey"))
          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_enum_value("fieldKind", @backing_store.get("fieldKind"))
          writer.write_object_value("newValue", @backing_store.get("newValue"))
          writer.write_enum_value("operation", @backing_store.get("operation"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
