# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Per-item result of a contacts batch, in request order
      class ContactBatchItemResult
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

        # The contact the item resolved to; absent when failed
        def contact_id
          @backing_store.get("contactId")
        end

        def contact_id=(value)
          @backing_store.set("contactId", value)
        end

        # Why a `failed` item was refused, shaped like the problem the item alone would have beenanswered with: its `code`, `status`, `detail` and `errors`, whose pointers are into therequest (`/contacts/1/email`). Null when the item succeeded
        def error
          @backing_store.get("error")
        end

        def error=(value)
          @backing_store.set("error", value)
        end

        # Zero-based position of the item in the request
        def index
          @backing_store.get("index")
        end

        def index=(value)
          @backing_store.set("index", value)
        end

        # created or updated on success; failed when the item was rejected
        def status
          @backing_store.get("status")
        end

        def status=(value)
          @backing_store.set("status", value)
        end

        # Traits of the item worth a look; absent when there are none or the item failed
        def warnings
          @backing_store.get("warnings")
        end

        def warnings=(value)
          @backing_store.set("warnings", value)
        end

        # Instantiates a new ContactBatchItemResult and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a contact_batch_item_result
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ContactBatchItemResult.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "contactId" => ->(n) { @backing_store.set("contactId", n.get_string_value) },
            "error" => ->(n) { @backing_store.set("error", n.get_object_value(->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) })) },
            "index" => ->(n) { @backing_store.set("index", n.get_number_value) },
            "status" => ->(n) { @backing_store.set("status", n.get_enum_value(Sphericon::Generated::Models::ContactBatchStatus)) },
            "warnings" => ->(n) { @backing_store.set("warnings", n.get_collection_of_enum_values(Sphericon::Generated::Models::ContactBatchWarning)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_string_value("contactId", @backing_store.get("contactId"))
          writer.write_object_value("error", @backing_store.get("error"))
          writer.write_number_value("index", @backing_store.get("index"))
          writer.write_enum_value("status", @backing_store.get("status"))
          writer.write_collection_of_enum_values("warnings", @backing_store.get("warnings"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
