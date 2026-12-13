# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A Tracking domain of the Workspace (ADR 0071): a host of its own on which the links of its mail and the first-party tracker are served
      class TrackingDomainResource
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

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # The host, lower case with IDN as punycode, e.g. "t.example.com"
        def host
          @backing_store.get("host")
        end

        def host=(value)
          @backing_store.set("host", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # When the host was most recently checked (null = never)
        def last_checked_at
          @backing_store.get("lastCheckedAt")
        end

        def last_checked_at=(value)
          @backing_store.set("lastCheckedAt", value)
        end

        # The TXT record to publish beside the CNAME, which shows the host is this Workspace's: everycheck needs both (ADR 0173)
        def ownership_record
          @backing_store.get("ownershipRecord")
        end

        def ownership_record=(value)
          @backing_store.set("ownershipRecord", value)
        end

        # Why the host is not advancing; absent when nothing holds it back
        def reason
          @backing_store.get("reason")
        end

        def reason=(value)
          @backing_store.set("reason", value)
        end

        # The CNAME to publish
        def record
          @backing_store.get("record")
        end

        def record=(value)
          @backing_store.set("record", value)
        end

        # What the host does for the Workspace
        def rotation_state
          @backing_store.get("rotationState")
        end

        def rotation_state=(value)
          @backing_store.set("rotationState", value)
        end

        # When the host first served (null = never): only a host that served is retired rather than deleted
        def served_at
          @backing_store.get("servedAt")
        end

        def served_at=(value)
          @backing_store.set("servedAt", value)
        end

        # Where the host is on its way to serving
        def serving_state
          @backing_store.get("servingState")
        end

        def serving_state=(value)
          @backing_store.set("servingState", value)
        end

        # When the serving state most recently changed (null = never)
        def serving_state_changed_at
          @backing_store.get("servingStateChangedAt")
        end

        def serving_state_changed_at=(value)
          @backing_store.set("servingStateChangedAt", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new TrackingDomainResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a tracking_domain_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          TrackingDomainResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "host" => ->(n) { @backing_store.set("host", n.get_string_value) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "lastCheckedAt" => ->(n) { @backing_store.set("lastCheckedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "ownershipRecord" => ->(n) { @backing_store.set("ownershipRecord", n.get_object_value(->(pn) { Sphericon::Generated::Models::DnsRecord.create_from_discriminator_value(pn) })) },
            "reason" => ->(n) { @backing_store.set("reason", n.get_enum_value(Sphericon::Generated::Models::TrackingReason)) },
            "record" => ->(n) { @backing_store.set("record", n.get_object_value(->(pn) { Sphericon::Generated::Models::CnameRecord.create_from_discriminator_value(pn) })) },
            "rotationState" => ->(n) { @backing_store.set("rotationState", n.get_enum_value(Sphericon::Generated::Models::TrackingDomainRotationState)) },
            "servedAt" => ->(n) { @backing_store.set("servedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "servingState" => ->(n) { @backing_store.set("servingState", n.get_enum_value(Sphericon::Generated::Models::TrackingDomainServingState)) },
            "servingStateChangedAt" => ->(n) { @backing_store.set("servingStateChangedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_string_value("host", @backing_store.get("host"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_object_value("lastCheckedAt", @backing_store.get("lastCheckedAt"))
          writer.write_object_value("ownershipRecord", @backing_store.get("ownershipRecord"))
          writer.write_enum_value("reason", @backing_store.get("reason"))
          writer.write_object_value("record", @backing_store.get("record"))
          writer.write_enum_value("rotationState", @backing_store.get("rotationState"))
          writer.write_object_value("servedAt", @backing_store.get("servedAt"))
          writer.write_enum_value("servingState", @backing_store.get("servingState"))
          writer.write_object_value("servingStateChangedAt", @backing_store.get("servingStateChangedAt"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
