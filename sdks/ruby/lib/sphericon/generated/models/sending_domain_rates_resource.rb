# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Complaint and bounce rates of one Sending domain over a trailing window (ADR 0011).Complaint rate is complaints / deliveries, both to the mailbox providers that report complaints(Outlook.com and the Yahoo family, ADR 0185), undefined while those deliveries are under thevolume floor; bounce rate is hard bounces / sent; sender rejection rate is sender rejections / sent.
      class SendingDomainRatesResource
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

        # Hard bounces over sent
        def bounce_rate
          @backing_store.get("bounceRate")
        end

        def bounce_rate=(value)
          @backing_store.set("bounceRate", value)
        end

        # The share of the window's deliveries the Complaint rate counts: its deliveries over everydelivery; the rate is null when nothing was delivered
        def complaint_coverage
          @backing_store.get("complaintCoverage")
        end

        def complaint_coverage=(value)
          @backing_store.set("complaintCoverage", value)
        end

        # Complaints over deliveries, both to the mailbox providers that report complaints; the rateis null while those deliveries are under the Instance's floor of reporting deliveries
        def complaint_rate
          @backing_store.get("complaintRate")
        end

        def complaint_rate=(value)
          @backing_store.set("complaintRate", value)
        end

        # The domain the rates are for
        def domain
          @backing_store.get("domain")
        end

        def domain=(value)
          @backing_store.set("domain", value)
        end

        # Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving siderefused because of the sender or the message, not the address. They are in no bounce rate. Therate is null only when nothing was sent.
        def sender_rejection_rate
          @backing_store.get("senderRejectionRate")
        end

        def sender_rejection_rate=(value)
          @backing_store.set("senderRejectionRate", value)
        end

        # Sending domain id
        def sending_domain_id
          @backing_store.get("sendingDomainId")
        end

        def sending_domain_id=(value)
          @backing_store.set("sendingDomainId", value)
        end

        # Trailing window the rates cover, in days
        def window_days
          @backing_store.get("windowDays")
        end

        def window_days=(value)
          @backing_store.set("windowDays", value)
        end

        # Instantiates a new SendingDomainRatesResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sending_domain_rates_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendingDomainRatesResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "bounceRate" => ->(n) { @backing_store.set("bounceRate", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "complaintCoverage" => ->(n) { @backing_store.set("complaintCoverage", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "complaintRate" => ->(n) { @backing_store.set("complaintRate", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "domain" => ->(n) { @backing_store.set("domain", n.get_string_value) },
            "senderRejectionRate" => ->(n) { @backing_store.set("senderRejectionRate", n.get_object_value(->(pn) { Sphericon::Generated::Models::RateTriple.create_from_discriminator_value(pn) })) },
            "sendingDomainId" => ->(n) { @backing_store.set("sendingDomainId", n.get_string_value) },
            "windowDays" => ->(n) { @backing_store.set("windowDays", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("bounceRate", @backing_store.get("bounceRate"))
          writer.write_object_value("complaintCoverage", @backing_store.get("complaintCoverage"))
          writer.write_object_value("complaintRate", @backing_store.get("complaintRate"))
          writer.write_string_value("domain", @backing_store.get("domain"))
          writer.write_object_value("senderRejectionRate", @backing_store.get("senderRejectionRate"))
          writer.write_string_value("sendingDomainId", @backing_store.get("sendingDomainId"))
          writer.write_number_value("windowDays", @backing_store.get("windowDays"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
