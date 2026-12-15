# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The figures of the email messages sent to one Mailbox provider's domains (ADR 0185), each ratebeside its denominator as a (numerator, denominator, rate) triple, with no volume floor: a smallrow reads as small. Display only: no limit reads a row. The provider is read when the figuresare read, from where the recipient domain's mail goes, so a domain not yet looked up is in therow of its own until it is.
      class MailboxProviderFigures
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

        # Messages the provider reported bounced, hard, soft or a Sender rejection, over the messages sent
        def bounced
          @backing_store.get("bounced")
        end

        def bounced=(value)
          @backing_store.set("bounced", value)
        end

        # Tracked messages a person clicked, over the tracked messages sent (ADR 0120), as the click rate counts them
        def clicked
          @backing_store.get("clicked")
        end

        def clicked=(value)
          @backing_store.set("clicked", value)
        end

        # Messages a recipient complained about, whatever the provider
        def complained_count
          @backing_store.get("complainedCount")
        end

        def complained_count=(value)
          @backing_store.set("complainedCount", value)
        end

        # Complaints over delivered messages; null on the row of a provider that reports no complaints (only Microsoft's consumer mail and the Yahoo family do), and on the row of the domains not yet looked up, never 0
        def complaint_rate
          @backing_store.get("complaintRate")
        end

        def complaint_rate=(value)
          @backing_store.set("complaintRate", value)
        end

        # Messages the provider reported delivered over the messages sent
        def delivered
          @backing_store.get("delivered")
        end

        def delivered=(value)
          @backing_store.set("delivered", value)
        end

        # The Mailbox provider; null on the row of the domains not yet looked up (and of the messages whose address an Erasure cleared)
        def provider
          @backing_store.get("provider")
        end

        def provider=(value)
          @backing_store.set("provider", value)
        end

        # Messages handed to the provider whose answer never came (ADR 0245), beside the ones sent: in no rate, as no delivery or bounce of them is known
        def unconfirmed_count
          @backing_store.get("unconfirmedCount")
        end

        def unconfirmed_count=(value)
          @backing_store.set("unconfirmedCount", value)
        end

        # Instantiates a new MailboxProviderFigures and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a mailbox_provider_figures
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          MailboxProviderFigures.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bounced" => ->(n) { @backing_store.set("bounced", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "clicked" => ->(n) { @backing_store.set("clicked", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "complainedCount" => ->(n) { @backing_store.set("complainedCount", n.get_number_value) },
            "complaintRate" => ->(n) { @backing_store.set("complaintRate", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "delivered" => ->(n) { @backing_store.set("delivered", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "provider" => ->(n) { @backing_store.set("provider", n.get_enum_value(Sphericon::Generated::Models::MailboxProvider)) },
            "unconfirmedCount" => ->(n) { @backing_store.set("unconfirmedCount", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("bounced", @backing_store.get("bounced"))
          writer.write_object_value("clicked", @backing_store.get("clicked"))
          writer.write_number_value("complainedCount", @backing_store.get("complainedCount"))
          writer.write_object_value("complaintRate", @backing_store.get("complaintRate"))
          writer.write_object_value("delivered", @backing_store.get("delivered"))
          writer.write_enum_value("provider", @backing_store.get("provider"))
          writer.write_number_value("unconfirmedCount", @backing_store.get("unconfirmedCount"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
