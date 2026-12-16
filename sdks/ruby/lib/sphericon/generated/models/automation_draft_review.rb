# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What a person approves when they publish an automation (ADR 0132): who wrote its draft since it was last published, and the hosts it reaches. It warns and never blocks.
      class AutomationDraftReview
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

        # Every author of a change to the automation's draft since it was last published, earliest first; none when it has no draft
        def authors
          @backing_store.get("authors")
        end

        def authors=(value)
          @backing_store.set("authors", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Every host the links and images of the draft's messages reach (the live version's when it has no draft), and the host of every HTTP step URL the draft adds against the live version, each once and by name, then the links whose host is decided per recipient. An HTTP step shows only its host, never its URL
        def hosts
          @backing_store.get("hosts")
        end

        def hosts=(value)
          @backing_store.set("hosts", value)
        end

        # The automation's revision the review was computed on (ADR 0119): Publish names the revision it approves
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # Structural warnings of the definition this review would publish. A warning alone never blocks Publish.
        def structural_warnings
          @backing_store.get("structuralWarnings")
        end

        def structural_warnings=(value)
          @backing_store.set("structuralWarnings", value)
        end

        # Instantiates a new AutomationDraftReview and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a automation_draft_review
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AutomationDraftReview.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "authors" => ->(n) { @backing_store.set("authors", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::Author.create_from_discriminator_value(pn) })) },
            "hosts" => ->(n) { @backing_store.set("hosts", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::ReviewHost.create_from_discriminator_value(pn) })) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "structuralWarnings" => ->(n) { @backing_store.set("structuralWarnings", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AutomationStructuralWarning.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_collection_of_object_values("authors", @backing_store.get("authors"))
          writer.write_collection_of_object_values("hosts", @backing_store.get("hosts"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_collection_of_object_values("structuralWarnings", @backing_store.get("structuralWarnings"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
