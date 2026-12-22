# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The data of `audit.entry`: the entry as the Audit log shows it
      class AuditEntryWebhookData
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # What an Audit entry says was done, as `<entity>.<verb>`: an action the server records on itsown, or the create, update or delete of an audited object
        def action
          @backing_store.get("action")
        end

        def action=(value)
          @backing_store.set("action", value)
        end

        # The actor of an Audit entry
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

        # What the actor acted with; null for the system and a staff member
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

        # The ip property
        def ip
          @backing_store.get("ip")
        end

        def ip=(value)
          @backing_store.set("ip", value)
        end

        # The requestId property
        def request_id
          @backing_store.get("requestId")
        end

        def request_id=(value)
          @backing_store.set("requestId", value)
        end

        # What an audited change was done to
        def target
          @backing_store.get("target")
        end

        def target=(value)
          @backing_store.set("target", value)
        end

        # The userAgent property
        def user_agent
          @backing_store.get("userAgent")
        end

        def user_agent=(value)
          @backing_store.set("userAgent", value)
        end

        # Instantiates a new AuditEntryWebhookData and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a audit_entry_webhook_data
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AuditEntryWebhookData.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "action" => ->(n) { @backing_store.set("action", n.get_enum_value(Sphericon::Generated::Models::AuditAction)) },
            "actor" => ->(n) { @backing_store.set("actor", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditActor.create_from_discriminator_value(pn) })) },
            "credential" => ->(n) { @backing_store.set("credential", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditCredential.create_from_discriminator_value(pn) })) },
            "diff" => ->(n) { @backing_store.set("diff", n.get_object_value(->(pn) { Sphericon::Generated::Models::JsonObject.create_from_discriminator_value(pn) })) },
            "ip" => ->(n) { @backing_store.set("ip", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditEntryWebhookDataIp.create_from_discriminator_value(pn) })) },
            "requestId" => ->(n) { @backing_store.set("requestId", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditEntryWebhookDataRequestId.create_from_discriminator_value(pn) })) },
            "target" => ->(n) { @backing_store.set("target", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditTarget.create_from_discriminator_value(pn) })) },
            "userAgent" => ->(n) { @backing_store.set("userAgent", n.get_object_value(->(pn) { Sphericon::Generated::Models::AuditEntryWebhookDataUserAgent.create_from_discriminator_value(pn) })) }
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
          writer.write_object_value("ip", @backing_store.get("ip"))
          writer.write_object_value("requestId", @backing_store.get("requestId"))
          writer.write_object_value("target", @backing_store.get("target"))
          writer.write_object_value("userAgent", @backing_store.get("userAgent"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
