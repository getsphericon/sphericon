# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Choices for walking an Automation version for a Contact.
      class PathPreviewInput
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel

        # Stores model information.
        attr_accessor :backing_store

        # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # Sample Trigger Event properties, including the Enrollment key when configured.
        def event_properties
          @backing_store.get("eventProperties")
        end

        def event_properties=(value)
          @backing_store.set("eventProperties", value)
        end

        # Sample 2xx JSON bodies by HTTP Step name.
        def http_samples
          @backing_store.get("httpSamples")
        end

        def http_samples=(value)
          @backing_store.set("httpSamples", value)
        end

        # The version property
        def version
          @backing_store.get("version")
        end

        def version=(value)
          @backing_store.set("version", value)
        end

        # Assumed outcomes by Wait for event Step ID. Unspecified waits time out.
        def wait_outcomes
          @backing_store.get("waitOutcomes")
        end

        def wait_outcomes=(value)
          @backing_store.set("waitOutcomes", value)
        end

        # Instantiates a new PathPreviewInput and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a path_preview_input
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          PathPreviewInput.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "eventProperties" => ->(n) { @backing_store.set("eventProperties", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "httpSamples" => ->(n) { @backing_store.set("httpSamples", n.get_object_value(->(pn) { Sphericon::Generated::Models::PreviewHttpSamples.create_from_discriminator_value(pn) })) },
            "version" => ->(n) { @backing_store.set("version", n.get_enum_value(Sphericon::Generated::Models::PathPreviewVersion)) },
            "waitOutcomes" => ->(n) { @backing_store.set("waitOutcomes", n.get_object_value(->(pn) { Sphericon::Generated::Models::PreviewWaitOutcomes.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_object_value("eventProperties", @backing_store.get("eventProperties"))
          writer.write_object_value("httpSamples", @backing_store.get("httpSamples"))
          writer.write_enum_value("version", @backing_store.get("version"))
          writer.write_object_value("waitOutcomes", @backing_store.get("waitOutcomes"))
        end
      end
    end
  end
end
