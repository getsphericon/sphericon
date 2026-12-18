# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # Outbound webhook endpoint. The HMAC signing secret is deliberately absent:it is never returned through the external API (view it in the app).
      class WebhookResource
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

        # The version of the API the endpoint was created at and pins (ADR 0222). Each delivery names it inits `Sphericon-Version` header. Only one version exists, so the payload does not depend on it yet:once a second version exists, the payload is shaped by it
        def api_version
          @backing_store.get("apiVersion")
        end

        def api_version=(value)
          @backing_store.set("apiVersion", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # When the endpoint was turned off; absent while it is enabled
        def disabled_at
          @backing_store.get("disabledAt")
        end

        def disabled_at=(value)
          @backing_store.set("disabledAt", value)
        end

        # Why the endpoint is off; present exactly when `disabledAt` is
        def disabled_reason
          @backing_store.get("disabledReason")
        end

        def disabled_reason=(value)
          @backing_store.set("disabledReason", value)
        end

        # Whether the endpoint receives deliveries: true while it has no `disabledAt`
        def enabled
          @backing_store.get("enabled")
        end

        def enabled=(value)
          @backing_store.set("enabled", value)
        end

        # Event selections. An empty filter receives all ordinary live Workspace Events. Operational Events always require explicit selection.
        def event_types
          @backing_store.get("eventTypes")
        end

        def event_types=(value)
          @backing_store.set("eventTypes", value)
        end

        # Present while deliveries are failing; cleared by the next 2xx
        def failure
          @backing_store.get("failure")
        end

        def failure=(value)
          @backing_store.set("failure", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Destination URL events are POSTed to
        def url
          @backing_store.get("url")
        end

        def url=(value)
          @backing_store.set("url", value)
        end

        # Instantiates a new WebhookResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a webhook_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WebhookResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "apiVersion" => ->(n) { @backing_store.set("apiVersion", n.get_enum_value(Sphericon::Generated::Models::ApiVersion)) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "disabledAt" => ->(n) { @backing_store.set("disabledAt", n.get_date_time_value) },
            "disabledReason" => ->(n) { @backing_store.set("disabledReason", n.get_enum_value(Sphericon::Generated::Models::WebhookDisabledReason)) },
            "enabled" => ->(n) { @backing_store.set("enabled", n.get_boolean_value) },
            "eventTypes" => ->(n) { @backing_store.set("eventTypes", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::WebhookEventSelection.create_from_discriminator_value(pn) })) },
            "failure" => ->(n) { @backing_store.set("failure", n.get_object_value(->(pn) { Sphericon::Generated::Models::WebhookFailure.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) },
            "url" => ->(n) { @backing_store.set("url", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("apiVersion", @backing_store.get("apiVersion"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_date_time_value("disabledAt", @backing_store.get("disabledAt"))
          writer.write_enum_value("disabledReason", @backing_store.get("disabledReason"))
          writer.write_boolean_value("enabled", @backing_store.get("enabled"))
          writer.write_collection_of_object_values("eventTypes", @backing_store.get("eventTypes"))
          writer.write_object_value("failure", @backing_store.get("failure"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_string_value("url", @backing_store.get("url"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
