# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # SES's event-publishing form as a create writes it
      class CreateSesEventPublishingFormInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The form property
        def form
          @backing_store.get("form")
        end

        def form=(value)
          @backing_store.set("form", value)
        end

        # The HTTP basic auth password the sender posts with. Stored encrypted, never returned. On an update blank keeps the saved one while the adapter and form stay the same, and a new one rotates it: the old one stays accepted until it is retired. A create requires it
        def secret
          @backing_store.get("secret")
        end

        def secret=(value)
          @backing_store.set("secret", value)
        end

        # The HTTP basic auth user name the sender posts with
        def user
          @backing_store.get("user")
        end

        def user=(value)
          @backing_store.set("user", value)
        end

        # Instantiates a new CreateSesEventPublishingFormInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a create_ses_event_publishing_form_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CreateSesEventPublishingFormInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "form" => ->(n) { @backing_store.set("form", n.get_enum_value(Sphericon::Generated::Models::CreateSesEventPublishingFormInputForm)) },
            "secret" => ->(n) { @backing_store.set("secret", n.get_string_value) },
            "user" => ->(n) { @backing_store.set("user", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("form", @backing_store.get("form"))
          writer.write_string_value("secret", @backing_store.get("secret"))
          writer.write_string_value("user", @backing_store.get("user"))
        end
      end
    end
  end
end
