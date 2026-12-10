# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One immutable Audit entry (Enterprise)
      class AuditEntryResource
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # What was done
        def action
          @backing_store.get("action")
        end

        def action=(value)
          @backing_store.set("action", value)
        end

        # Who did it
        def actor
          @backing_store.get("actor")
        end

        def actor=(value)
          @backing_store.set("actor", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # What the actor acted with; null for the system, a staff member and work the server does for a User
        def credential
          @backing_store.get("credential")
        end

        def credential=(value)
          @backing_store.set("credential", value)
        end

        # Before/after of the changed fields; secrets appear as changed only
        def diff
          @backing_store.get("diff")
        end

        def diff=(value)
          @backing_store.set("diff", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Client address of the change
        def ip
          @backing_store.get("ip")
        end

        def ip=(value)
          @backing_store.set("ip", value)
        end

        # When the change happened
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # Request id of the change
        def request_id
          @backing_store.get("requestId")
        end

        def request_id=(value)
          @backing_store.set("requestId", value)
        end

        # What it was done to
        def target
          @backing_store.get("target")
        end

        def target=(value)
          @backing_store.set("target", value)
        end

        # Client user agent of the change
        def user_agent
          @backing_store.get("userAgent")
        end

        def user_agent=(value)
          @backing_store.set("userAgent", value)
        end

        # Instantiates a new AuditEntryResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a audit_entry_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AuditEntryResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_enum_value(Sphericon::Generated::Models::AuditAction)) },
            "actor" => ->(n) { @backing_store.set("actor", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditActor.create_from_discriminator_value(pn) })) },
            "credential" => ->(n) { @backing_store.set("credential", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditCredential.create_from_discriminator_value(pn) })) },
            "diff" => ->(n) { @backing_store.set("diff", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "ip" => ->(n) { @backing_store.set("ip", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditEntryResourceIp.create_from_discriminator_value(pn) })) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_date_time_value) },
            "requestId" => ->(n) { @backing_store.set("requestId", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditEntryResourceRequestId.create_from_discriminator_value(pn) })) },
            "target" => ->(n) { @backing_store.set("target", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditTarget.create_from_discriminator_value(pn) })) },
            "userAgent" => ->(n) { @backing_store.set("userAgent", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditEntryResourceUserAgent.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("action", @backing_store.get("action"))
          writer.write_object_value("actor", @backing_store.get("actor"))
          writer.write_object_value("credential", @backing_store.get("credential"))
          writer.write_object_value("diff", @backing_store.get("diff"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("ip", @backing_store.get("ip"))
          writer.write_date_time_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_object_value("requestId", @backing_store.get("requestId"))
          writer.write_object_value("target", @backing_store.get("target"))
          writer.write_object_value("userAgent", @backing_store.get("userAgent"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
