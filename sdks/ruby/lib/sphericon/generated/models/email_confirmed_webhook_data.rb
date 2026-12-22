# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `email.confirmed` (ADR 0013)
      class EmailConfirmedWebhookData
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

        # The brand the person agreed to hear from, on an imported Confirmation
        def brand
          @backing_store.get("brand")
        end

        def brand=(value)
          @backing_store.set("brand", value)
        end

        # The contactId property
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # The confirmed address
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The confirming client's address, on a double opt-in
        def ip
          @backing_store.get("ip")
        end

        def ip=(value)
          @backing_store.set("ip", value)
        end

        # How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on), carried (the email Confirmation of the Contact's previous address, which followed it to a new one; the weakest). A Confirmation is replaced only by a stronger one.
        def provenance
          @backing_store.get("provenance")
        end

        def provenance=(value)
          @backing_store.set("provenance", value)
        end

        # Where the consent was collected, on an imported Confirmation
        def source
          @backing_store.get("source")
        end

        def source=(value)
          @backing_store.set("source", value)
        end

        # The wording the person was shown, on an imported Confirmation
        def wording
          @backing_store.get("wording")
        end

        def wording=(value)
          @backing_store.set("wording", value)
        end

        # Instantiates a new EmailConfirmedWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a email_confirmed_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EmailConfirmedWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "brand" => ->(n) { @backing_store.set("brand", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailConfirmedWebhookDataBrand.create_from_discriminator_value(pn) })) },
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "email" => ->(n) { @backing_store.set("email", n.get_string_value) },
            "ip" => ->(n) { @backing_store.set("ip", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailConfirmedWebhookDataIp.create_from_discriminator_value(pn) })) },
            "provenance" => ->(n) { @backing_store.set("provenance", n.get_enum_value(Sphericon::Generated::Models::ConfirmationProvenance)) },
            "source" => ->(n) { @backing_store.set("source", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailConfirmedWebhookDataSource.create_from_discriminator_value(pn) })) },
            "wording" => ->(n) { @backing_store.set("wording", n.get_object_value(->(pn) { Sphericon::Generated::Models::EmailConfirmedWebhookDataWording.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("brand", @backing_store.get("brand"))
          writer.write_object_value("contactId", @backing_store.get("contactId"))
          writer.write_string_value("email", @backing_store.get("email"))
          writer.write_object_value("ip", @backing_store.get("ip"))
          writer.write_enum_value("provenance", @backing_store.get("provenance"))
          writer.write_object_value("source", @backing_store.get("source"))
          writer.write_object_value("wording", @backing_store.get("wording"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
