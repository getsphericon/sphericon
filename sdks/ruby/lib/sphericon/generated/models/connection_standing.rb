# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # What the provider says about a Connection's account (ADR 0327). A stopped account or refused credentials hold every Integration through the Connection; the rest are warnings. A save of new credentials clears all of it.
      class ConnectionStanding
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

        # What the provider last said it is doing about the account's sending; null is nothing.
        def enforcement
          @backing_store.get("enforcement")
        end

        def enforcement=(value)
          @backing_store.set("enforcement", value)
        end

        # Why the Connection holds every Integration through it, `settings_unusable`, `provider_stopped` or `provider_refused`; null when it holds none.
        def hold
          @backing_store.get("hold")
        end

        def hold=(value)
          @backing_store.set("hold", value)
        end

        # When the quota was last read, successfully or not; null before the first read.
        def quota_checked_at
          @backing_store.get("quotaCheckedAt")
        end

        def quota_checked_at=(value)
          @backing_store.set("quotaCheckedAt", value)
        end

        # Whether the last read succeeded and carried no quota: the provider does not tell it, and only the limit set on the Connection applies.
        def quota_not_reported
          @backing_store.get("quotaNotReported")
        end

        def quota_not_reported=(value)
          @backing_store.set("quotaNotReported", value)
        end

        # When the read first failed, in the failing run it is still in; null while reads succeed. A failed read warns and never lifts an earlier stop.
        def quota_unavailable_since
          @backing_store.get("quotaUnavailableSince")
        end

        def quota_unavailable_since=(value)
          @backing_store.set("quotaUnavailableSince", value)
        end

        # When a send found the provider refusing the Connection's credentials; null while none has.
        def refused_at
          @backing_store.get("refusedAt")
        end

        def refused_at=(value)
          @backing_store.set("refusedAt", value)
        end

        # The most messages per rolling 24 hours the provider reports the account allows; null when it reports none.
        def reported_max_per_day
          @backing_store.get("reportedMaxPerDay")
        end

        def reported_max_per_day=(value)
          @backing_store.set("reportedMaxPerDay", value)
        end

        # The most messages per second the provider reports the account allows; null when it reports none.
        def reported_max_per_second
          @backing_store.get("reportedMaxPerSecond")
        end

        def reported_max_per_second=(value)
          @backing_store.set("reportedMaxPerSecond", value)
        end

        # Whether the provider last said the account is in its sandbox.
        def sandbox
          @backing_store.get("sandbox")
        end

        def sandbox=(value)
          @backing_store.set("sandbox", value)
        end

        # Why the app cannot use the stored settings, which holds every Integration through the Connection until a new authorization; null while it can.
        def settings_fault
          @backing_store.get("settingsFault")
        end

        def settings_fault=(value)
          @backing_store.set("settingsFault", value)
        end

        # Since when the app cannot use the stored settings; null while it can.
        def settings_stopped_at
          @backing_store.get("settingsStoppedAt")
        end

        def settings_stopped_at=(value)
          @backing_store.set("settingsStoppedAt", value)
        end

        # What is worth flagging about the account; empty when nothing is.
        def warnings
          @backing_store.get("warnings")
        end

        def warnings=(value)
          @backing_store.set("warnings", value)
        end

        # Instantiates a new ConnectionStanding and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a connection_standing
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConnectionStanding.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "enforcement" => ->(n) { @backing_store.set("enforcement", n.get_enum_value(Sphericon::Generated::Models::ProviderEnforcement)) },
            "hold" => ->(n) { @backing_store.set("hold", n.get_enum_value(Sphericon::Generated::Models::HoldReason)) },
            "quotaCheckedAt" => ->(n) { @backing_store.set("quotaCheckedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "quotaNotReported" => ->(n) { @backing_store.set("quotaNotReported", n.get_boolean_value) },
            "quotaUnavailableSince" => ->(n) { @backing_store.set("quotaUnavailableSince", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "refusedAt" => ->(n) { @backing_store.set("refusedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "reportedMaxPerDay" => ->(n) { @backing_store.set("reportedMaxPerDay", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionStandingReportedMaxPerDay.create_from_discriminator_value(pn) })) },
            "reportedMaxPerSecond" => ->(n) { @backing_store.set("reportedMaxPerSecond", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConnectionStandingReportedMaxPerSecond.create_from_discriminator_value(pn) })) },
            "sandbox" => ->(n) { @backing_store.set("sandbox", n.get_boolean_value) },
            "settingsFault" => ->(n) { @backing_store.set("settingsFault", n.get_enum_value(Sphericon::Generated::Models::ConnectionSettingsFault)) },
            "settingsStoppedAt" => ->(n) { @backing_store.set("settingsStoppedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "warnings" => ->(n) { @backing_store.set("warnings", n.get_collection_of_enum_values(Sphericon::Generated::Models::ConnectionStandingWarning)) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_enum_value("enforcement", @backing_store.get("enforcement"))
          writer.write_enum_value("hold", @backing_store.get("hold"))
          writer.write_object_value("quotaCheckedAt", @backing_store.get("quotaCheckedAt"))
          writer.write_boolean_value("quotaNotReported", @backing_store.get("quotaNotReported"))
          writer.write_object_value("quotaUnavailableSince", @backing_store.get("quotaUnavailableSince"))
          writer.write_object_value("refusedAt", @backing_store.get("refusedAt"))
          writer.write_object_value("reportedMaxPerDay", @backing_store.get("reportedMaxPerDay"))
          writer.write_object_value("reportedMaxPerSecond", @backing_store.get("reportedMaxPerSecond"))
          writer.write_boolean_value("sandbox", @backing_store.get("sandbox"))
          writer.write_enum_value("settingsFault", @backing_store.get("settingsFault"))
          writer.write_object_value("settingsStoppedAt", @backing_store.get("settingsStoppedAt"))
          writer.write_collection_of_enum_values("warnings", @backing_store.get("warnings"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
