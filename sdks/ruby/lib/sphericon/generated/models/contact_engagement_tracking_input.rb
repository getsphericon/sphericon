# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Engagement tracking consent a contact upsert item carries, per Destination of the contact
      class ContactEngagementTrackingInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The consent of the contact's email address: the item's, else the one the contact has
        def email
          @backing_store.get("email")
        end

        def email=(value)
          @backing_store.set("email", value)
        end

        # The consent of the contact's phone on SMS: the item's, else the one the contact has
        def sms
          @backing_store.get("sms")
        end

        def sms=(value)
          @backing_store.set("sms", value)
        end

        # Instantiates a new ContactEngagementTrackingInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_engagement_tracking_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactEngagementTrackingInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "email" => ->(n) { @backing_store.set("email", n.get_object_value(->(pn) { Sphericon::Generated::Models::EngagementTrackingObservationInput.create_from_discriminator_value(pn) })) },
            "sms" => ->(n) { @backing_store.set("sms", n.get_object_value(->(pn) { Sphericon::Generated::Models::EngagementTrackingObservationInput.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("email", @backing_store.get("email"))
          writer.write_object_value("sms", @backing_store.get("sms"))
        end
      end
    end
  end
end
