# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Send a single transactional email by rendering a referenced template.
      class SendTransactionalEmailInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # The destination email address
        def destination
          @backing_store.get("destination")
        end

        def destination=(value)
          @backing_store.set("destination", value)
        end

        # The Template to render at send time (bound by reference, not copied)
        def template_id
          @backing_store.get("templateId")
        end

        def template_id=(value)
          @backing_store.set("templateId", value)
        end

        # Track opens and clicks of this message (default false). The email then carries an openpixel and its links are rewritten; it stays transactional: no unsubscribe link, the sameeligibility and Suppression. Events attach to the Contact the address resolves to, elseare kept by address.
        def track
          @backing_store.get("track")
        end

        def track=(value)
          @backing_store.set("track", value)
        end

        # Per-call variables merged into the template's subject and body (Liquid `{{ }}`)
        def variables
          @backing_store.get("variables")
        end

        def variables=(value)
          @backing_store.set("variables", value)
        end

        # Instantiates a new SendTransactionalEmailInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("track", false)
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a send_transactional_email_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          SendTransactionalEmailInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "destination" => ->(n) { @backing_store.set("destination", n.get_string_value) },
            "templateId" => ->(n) { @backing_store.set("templateId", n.get_string_value) },
            "track" => ->(n) { @backing_store.set("track", n.get_boolean_value) },
            "variables" => ->(n) { @backing_store.set("variables", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("destination", @backing_store.get("destination"))
          writer.write_string_value("templateId", @backing_store.get("templateId"))
          writer.write_boolean_value("track", @backing_store.get("track"))
          writer.write_object_value("variables", @backing_store.get("variables"))
        end
      end
    end
  end
end
