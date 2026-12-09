# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The failure state of an endpoint that is currently failing; absent while it is healthy.
      class WebhookFailure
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

        # Deliveries that failed in a row
        def consecutive_failures
          @backing_store.get("consecutiveFailures")
        end

        def consecutive_failures=(value)
          @backing_store.set("consecutiveFailures", value)
        end

        # Kind of the latest failure
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # When the latest delivery failed
        def last_failure_at
          @backing_store.get("lastFailureAt")
        end

        def last_failure_at=(value)
          @backing_store.set("lastFailureAt", value)
        end

        # When the current run of failures began
        def since
          @backing_store.get("since")
        end

        def since=(value)
          @backing_store.set("since", value)
        end

        # HTTP status of the latest failure; present only for kind `http_status`
        def status
          @backing_store.get("status")
        end

        def status=(value)
          @backing_store.set("status", value)
        end

        # Instantiates a new WebhookFailure and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a webhook_failure
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WebhookFailure.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "consecutiveFailures" => ->(n) { @backing_store.set("consecutiveFailures", n.get_number_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::WebhookErrorKind)) },
            "lastFailureAt" => ->(n) { @backing_store.set("lastFailureAt", n.get_date_time_value) },
            "since" => ->(n) { @backing_store.set("since", n.get_date_time_value) },
            "status" => ->(n) { @backing_store.set("status", n.get_number_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_number_value("consecutiveFailures", @backing_store.get("consecutiveFailures"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_date_time_value("lastFailureAt", @backing_store.get("lastFailureAt"))
          writer.write_date_time_value("since", @backing_store.get("since"))
          writer.write_number_value("status", @backing_store.get("status"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
