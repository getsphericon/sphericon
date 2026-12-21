# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Counts and status of the saved run.
      class CustomerImportPage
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

        # The complete property
        def complete
          @backing_store.get("complete")
        end

        def complete=(value)
          @backing_store.set("complete", value)
        end

        # The created property
        def created
          @backing_store.get("created")
        end

        def created=(value)
          @backing_store.set("created", value)
        end

        # The failed property
        def failed
          @backing_store.get("failed")
        end

        def failed=(value)
          @backing_store.set("failed", value)
        end

        # The skipped property
        def skipped
          @backing_store.get("skipped")
        end

        def skipped=(value)
          @backing_store.set("skipped", value)
        end

        # The started property
        def started
          @backing_store.get("started")
        end

        def started=(value)
          @backing_store.set("started", value)
        end

        # The updated property
        def updated
          @backing_store.get("updated")
        end

        def updated=(value)
          @backing_store.set("updated", value)
        end

        # Instantiates a new CustomerImportPage and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a customer_import_page
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          CustomerImportPage.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "complete" => ->(n) { @backing_store.set("complete", n.get_boolean_value) },
            "created" => ->(n) { @backing_store.set("created", n.get_number_value) },
            "failed" => ->(n) { @backing_store.set("failed", n.get_boolean_value) },
            "skipped" => ->(n) { @backing_store.set("skipped", n.get_number_value) },
            "started" => ->(n) { @backing_store.set("started", n.get_boolean_value) },
            "updated" => ->(n) { @backing_store.set("updated", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("complete", @backing_store.get("complete"))
          writer.write_number_value("created", @backing_store.get("created"))
          writer.write_boolean_value("failed", @backing_store.get("failed"))
          writer.write_number_value("skipped", @backing_store.get("skipped"))
          writer.write_boolean_value("started", @backing_store.get("started"))
          writer.write_number_value("updated", @backing_store.get("updated"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
