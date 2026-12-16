# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Inbound adapter an Integration reads its callbacks with, as saved
      class InboundResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The adapter property
        def adapter
          @backing_store.get("adapter")
        end

        def adapter=(value)
          @backing_store.set("adapter", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The form SES's callbacks are read in, as saved
        def form
          @backing_store.get("form")
        end

        def form=(value)
          @backing_store.set("form", value)
        end

        # Whether the SMS over HTTP translator forwards Inbound messages.
        def receives_replies
          @backing_store.get("receivesReplies")
        end

        def receives_replies=(value)
          @backing_store.set("receivesReplies", value)
        end

        # What the sender reports besides bounces, delays and drops
        def reports
          @backing_store.get("reports")
        end

        def reports=(value)
          @backing_store.set("reports", value)
        end

        # The secret settings that are rotating: a retiring value is still accepted beside the current one
        def secrets_retiring
          @backing_store.get("secretsRetiring")
        end

        def secrets_retiring=(value)
          @backing_store.set("secretsRetiring", value)
        end

        # The secret settings that have a stored value, which no read shows
        def secrets_set
          @backing_store.get("secretsSet")
        end

        def secrets_set=(value)
          @backing_store.set("secretsSet", value)
        end

        # The basic auth user name the webhook is verified with
        def user
          @backing_store.get("user")
        end

        def user=(value)
          @backing_store.set("user", value)
        end

        # Instantiates a new InboundResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a inbound_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          InboundResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "adapter" => ->(n) { @backing_store.set("adapter", n.get_enum_value(Sphericon::Generated::Models::InboundResourceAdapter)) },
            "form" => ->(n) { @backing_store.set("form", n.get_object_value(->(pn) { Sphericon::Generated::Models::SesFormResource.create_from_discriminator_value(pn) })) },
            "receivesReplies" => ->(n) { @backing_store.set("receivesReplies", n.get_boolean_value) },
            "reports" => ->(n) { @backing_store.set("reports", n.get_collection_of_enum_values(Sphericon::Generated::Models::GenericReport)) },
            "secretsRetiring" => ->(n) { @backing_store.set("secretsRetiring", n.get_collection_of_enum_values(Sphericon::Generated::Models::PostmarkSecret)) },
            "secretsSet" => ->(n) { @backing_store.set("secretsSet", n.get_collection_of_enum_values(Sphericon::Generated::Models::PostmarkSecret)) },
            "user" => ->(n) { @backing_store.set("user", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("adapter", @backing_store.get("adapter"))
          writer.write_object_value("form", @backing_store.get("form"))
          writer.write_boolean_value("receivesReplies", @backing_store.get("receivesReplies"))
          writer.write_collection_of_enum_values("reports", @backing_store.get("reports"))
          writer.write_collection_of_enum_values("secretsRetiring", @backing_store.get("secretsRetiring"))
          writer.write_collection_of_enum_values("secretsSet", @backing_store.get("secretsSet"))
          writer.write_string_value("user", @backing_store.get("user"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
