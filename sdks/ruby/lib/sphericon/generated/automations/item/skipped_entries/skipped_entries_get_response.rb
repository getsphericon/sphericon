# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../../models/models"
require_relative "../../automations"

module Sphericon
  module Generated
    module Automations
      module Item
        module SkippedEntries
          # Paginated response
          class SkippedEntriesGetResponse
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

            # List of items
            def items
              @backing_store.get("items")
            end

            def items=(value)
              @backing_store.set("items", value)
            end

            # Page number (1-based)
            def page
              @backing_store.get("page")
            end

            def page=(value)
              @backing_store.set("page", value)
            end

            # Page size
            def page_size
              @backing_store.get("pageSize")
            end

            def page_size=(value)
              @backing_store.set("pageSize", value)
            end

            # Total number of elements
            def total_items
              @backing_store.get("totalItems")
            end

            def total_items=(value)
              @backing_store.set("totalItems", value)
            end

            # Total number of pages
            def total_pages
              @backing_store.get("totalPages")
            end

            def total_pages=(value)
              @backing_store.set("totalPages", value)
            end

            # Instantiates a new SkippedEntriesGetResponse and sets the default values.
            # @return a void
            def initialize
              @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
              @backing_store.set("AdditionalData", {})
            end

            # Creates a new instance of the appropriate class based on discriminator value
            # @param parse_node The parse node to use to read the discriminator value and create the object
            # @return a skipped_entries_get_response
            def self.create_from_discriminator_value(parse_node)
              raise StandardError, "parse_node cannot be null" if parse_node.nil?

              SkippedEntriesGetResponse.new
            end

            # The deserialization information for the current model
            # @return a i_dictionary
            def get_field_deserializers
              {
                "items" => ->(n) { @backing_store.set("items", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::SkippedEntryResource.create_from_discriminator_value(pn) })) },
                "page" => ->(n) { @backing_store.set("page", n.get_number_value) },
                "pageSize" => ->(n) { @backing_store.set("pageSize", n.get_number_value) },
                "totalItems" => ->(n) { @backing_store.set("totalItems", n.get_number_value) },
                "totalPages" => ->(n) { @backing_store.set("totalPages", n.get_number_value) }
              }
            end

            # Serializes information the current object
            # @param writer Serialization writer to use to serialize this model
            # @return a void
            def serialize(writer)
              raise StandardError, "writer cannot be null" if writer.nil?

              writer.write_collection_of_object_values("items", @backing_store.get("items"))
              writer.write_number_value("page", @backing_store.get("page"))
              writer.write_number_value("pageSize", @backing_store.get("pageSize"))
              writer.write_number_value("totalItems", @backing_store.get("totalItems"))
              writer.write_number_value("totalPages", @backing_store.get("totalPages"))
              writer.write_additional_data(@backing_store.get("AdditionalData"))
            end
          end
        end
      end
    end
  end
end
