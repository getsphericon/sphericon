# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The custom MAIL FROM domain set at SES on the Sending domain's identity
      class SendingDomainMailFrom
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

        # The custom MAIL FROM domain, e.g. "bounce.mail.acme.com"
        def domain
          @backing_store.get("domain")
        end

        def domain=(value)
          @backing_store.set("domain", value)
        end

        # What SES does with a send while its MX record fails
        def on_mx_failure
          @backing_store.get("onMxFailure")
        end

        def on_mx_failure=(value)
          @backing_store.set("onMxFailure", value)
        end

        # SES's status of it
        def status
          @backing_store.get("status")
        end

        def status=(value)
          @backing_store.set("status", value)
        end

        # Instantiates a new SendingDomainMailFrom and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a sending_domain_mail_from
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendingDomainMailFrom.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "domain" => ->(n) { @backing_store.set("domain", n.get_string_value) },
            "onMxFailure" => ->(n) { @backing_store.set("onMxFailure", n.get_enum_value(Sphericon::Generated::Models::MxFailureBehavior)) },
            "status" => ->(n) { @backing_store.set("status", n.get_enum_value(Sphericon::Generated::Models::MailFromStatus)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("domain", @backing_store.get("domain"))
          writer.write_enum_value("onMxFailure", @backing_store.get("onMxFailure"))
          writer.write_enum_value("status", @backing_store.get("status"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
