# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # The Workspace the token acts in
      class WorkspaceResource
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

        # Whether a Consent statement (ADR 0268) is still required before marketing email is armed:true while the Instance asks for one, the Workspace does not require confirmed opt-in and noperson has stated, in the console's Workspace settings, that its list agreed to receive itsmarketing. While true, Schedule and Send of an email Broadcast and Publish of an Automation withan email send step are a 409 consent_statement_required. Read-only: only a person states it.
        def consent_statement_required
          @backing_store.get("consentStatementRequired")
        end

        def consent_statement_required=(value)
          @backing_store.set("consentStatementRequired", value)
        end

        # The Engagement tracking default (ADR 0120): whether a Destination with no Engagement trackingconsent recorded has its opens and clicks tracked. Read-only: only a person changes it, in theconsole's Workspace settings.
        def engagement_tracking_default
          @backing_store.get("engagementTrackingDefault")
        end

        def engagement_tracking_default=(value)
          @backing_store.set("engagementTrackingDefault", value)
        end

        # The Workspace id: its short opaque public address
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Whether the click of a tracked link adds a Link identity token to a destination on one of`linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to therecipient's contact. Read-only: only a person changes it, in the console's tracking settings.
        def link_identity_enabled
          @backing_store.get("linkIdentityEnabled")
        end

        def link_identity_enabled=(value)
          @backing_store.set("linkIdentityEnabled", value)
        end

        # The hostnames of the Workspace's own sites a Link identity token may be added to a link of
        def link_identity_hosts
          @backing_store.get("linkIdentityHosts")
        end

        def link_identity_hosts=(value)
          @backing_store.set("linkIdentityHosts", value)
        end

        # Display name
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console's Workspace settings.
        def postal_address
          @backing_store.get("postalAddress")
        end

        def postal_address=(value)
          @backing_store.set("postalAddress", value)
        end

        # Whether email reaches an address only once it holds a Confirmation (confirmed opt-in, ADR0013); off, email is single opt-in by the Workspace's choice. Read-only: only a person turns iton, in the console's Workspace settings, affirming that the current mailable list consented.
        def require_confirmed_opt_in
          @backing_store.get("requireConfirmedOptIn")
        end

        def require_confirmed_opt_in=(value)
          @backing_store.set("requireConfirmedOptIn", value)
        end

        # The revision of the Workspace this answer shows (ADR 0119)
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # The Send cap the platform set on the Workspace, with its sends over the last 24 hours; nullwhen no Send cap applies
        def send_cap
          @backing_store.get("sendCap")
        end

        def send_cap=(value)
          @backing_store.set("sendCap", value)
        end

        # The IANA time zone every analytics report counts its days in (ADR 0057)
        def timezone
          @backing_store.get("timezone")
        end

        def timezone=(value)
          @backing_store.set("timezone", value)
        end

        # Instantiates a new WorkspaceResource and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a workspace_resource
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          WorkspaceResource.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "consentStatementRequired" => ->(n) { @backing_store.set("consentStatementRequired", n.get_boolean_value) },
            "engagementTrackingDefault" => ->(n) { @backing_store.set("engagementTrackingDefault", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingDecision)) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "linkIdentityEnabled" => ->(n) { @backing_store.set("linkIdentityEnabled", n.get_boolean_value) },
            "linkIdentityHosts" => ->(n) { @backing_store.set("linkIdentityHosts", n.get_collection_of_primitive_values(String)) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "postalAddress" => ->(n) { @backing_store.set("postalAddress", n.get_object_value(->(pn) { Sphericon::Generated::Models::PostalAddress.create_from_discriminator_value(pn) })) },
            "requireConfirmedOptIn" => ->(n) { @backing_store.set("requireConfirmedOptIn", n.get_boolean_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "sendCap" => ->(n) { @backing_store.set("sendCap", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendCap.create_from_discriminator_value(pn) })) },
            "timezone" => ->(n) { @backing_store.set("timezone", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_boolean_value("consentStatementRequired", @backing_store.get("consentStatementRequired"))
          writer.write_enum_value("engagementTrackingDefault", @backing_store.get("engagementTrackingDefault"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_boolean_value("linkIdentityEnabled", @backing_store.get("linkIdentityEnabled"))
          writer.write_collection_of_primitive_values("linkIdentityHosts", @backing_store.get("linkIdentityHosts"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_object_value("postalAddress", @backing_store.get("postalAddress"))
          writer.write_boolean_value("requireConfirmedOptIn", @backing_store.get("requireConfirmedOptIn"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_object_value("sendCap", @backing_store.get("sendCap"))
          writer.write_string_value("timezone", @backing_store.get("timezone"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
