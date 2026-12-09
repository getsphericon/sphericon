# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Everything held about one contact (subject access, GDPR Art. 15/20). Thedownload is this document streamed member by member; rendered message bodiesare never part of it.
      class ContactExportDocument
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

        # The contact's recipient rows in broadcasts
        def broadcast_recipients
          @backing_store.get("broadcastRecipients")
        end

        def broadcast_recipients=(value)
          @backing_store.set("broadcastRecipients", value)
        end

        # Confirmations for the contact's addresses
        def confirmations
          @backing_store.get("confirmations")
        end

        def confirmations=(value)
          @backing_store.set("confirmations", value)
        end

        # The contact
        def contact
          @backing_store.get("contact")
        end

        def contact=(value)
          @backing_store.set("contact", value)
        end

        # All events of the contact and its visitors
        def events
          @backing_store.get("events")
        end

        def events=(value)
          @backing_store.set("events", value)
        end

        # Delivery metadata of messages sent to the contact's addresses
        def outbound_messages
          @backing_store.get("outboundMessages")
        end

        def outbound_messages=(value)
          @backing_store.set("outboundMessages", value)
        end

        # Suppressions for the contact's addresses
        def suppressions
          @backing_store.get("suppressions")
        end

        def suppressions=(value)
          @backing_store.set("suppressions", value)
        end

        # Tags the contact carries
        def tags
          @backing_store.get("tags")
        end

        def tags=(value)
          @backing_store.set("tags", value)
        end

        # Opt-outs for the contact's addresses
        def unsubscribes
          @backing_store.get("unsubscribes")
        end

        def unsubscribes=(value)
          @backing_store.set("unsubscribes", value)
        end

        # Visitors bound to the contact
        def visitors
          @backing_store.get("visitors")
        end

        def visitors=(value)
          @backing_store.set("visitors", value)
        end

        # Instantiates a new ContactExportDocument and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_export_document
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactExportDocument.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "broadcastRecipients" => ->(n) { @backing_store.set("broadcastRecipients", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportBroadcastRecipient.create_from_discriminator_value(pn) })) },
            "confirmations" => ->(n) { @backing_store.set("confirmations", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportConfirmation.create_from_discriminator_value(pn) })) },
            "contact" => ->(n) { @backing_store.set("contact", n.get_object_value(->(pn) { Sphericon::Generated::Models::ContactExportContact.create_from_discriminator_value(pn) })) },
            "events" => ->(n) { @backing_store.set("events", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportEvent.create_from_discriminator_value(pn) })) },
            "outboundMessages" => ->(n) { @backing_store.set("outboundMessages", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportOutboundMessage.create_from_discriminator_value(pn) })) },
            "suppressions" => ->(n) { @backing_store.set("suppressions", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportSuppression.create_from_discriminator_value(pn) })) },
            "tags" => ->(n) { @backing_store.set("tags", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportTag.create_from_discriminator_value(pn) })) },
            "unsubscribes" => ->(n) { @backing_store.set("unsubscribes", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportUnsubscribe.create_from_discriminator_value(pn) })) },
            "visitors" => ->(n) { @backing_store.set("visitors", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ContactExportVisitor.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("broadcastRecipients", @backing_store.get("broadcastRecipients"))
          writer.write_collection_of_object_values("confirmations", @backing_store.get("confirmations"))
          writer.write_object_value("contact", @backing_store.get("contact"))
          writer.write_collection_of_object_values("events", @backing_store.get("events"))
          writer.write_collection_of_object_values("outboundMessages", @backing_store.get("outboundMessages"))
          writer.write_collection_of_object_values("suppressions", @backing_store.get("suppressions"))
          writer.write_collection_of_object_values("tags", @backing_store.get("tags"))
          writer.write_collection_of_object_values("unsubscribes", @backing_store.get("unsubscribes"))
          writer.write_collection_of_object_values("visitors", @backing_store.get("visitors"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
