# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A page of Engagement tracking consents, newest first by id, with the exact totals of the list (ADR 0342)
      class EngagementTrackingConsentPage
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

        # The items of the page, in the order of the list
        def items
          @backing_store.get("items")
        end

        def items=(value)
          @backing_store.set("items", value)
        end

        # How many items the whole list holds, whatever the page
        def total_items
          @backing_store.get("totalItems")
        end

        def total_items=(value)
          @backing_store.set("totalItems", value)
        end

        # How many pages the list holds at this `pageSize`; 0 for an empty list
        def total_pages
          @backing_store.get("totalPages")
        end

        def total_pages=(value)
          @backing_store.set("totalPages", value)
        end

        # Instantiates a new EngagementTrackingConsentPage and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a engagement_tracking_consent_page
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          EngagementTrackingConsentPage.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "items" => ->(n) { @backing_store.set("items", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::EngagementTrackingConsentResource.create_from_discriminator_value(pn) })) },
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
          writer.write_number_value("totalItems", @backing_store.get("totalItems"))
          writer.write_number_value("totalPages", @backing_store.get("totalPages"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
