# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One fact of a Destination's Consent history, at the time it occurred. The fields beside the kind are set on the kinds they describe and null on the rest
      class ConsentHistoryEntry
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

        # The brand a Confirmation's evidence names, as an import or the API brought it; null without one
        def brand
          @backing_store.get("brand")
        end

        def brand=(value)
          @backing_store.set("brand", value)
        end

        # Whether a Confirmation, a return or a grant was recorded through a link of a Captured message, so it counts only for sends that a Test inbox captures; false on every other fact
        def captured
          @backing_store.get("captured")
        end

        def captured=(value)
          @backing_store.set("captured", value)
        end

        # An observation that occurred before the standing state and so changed nothing (ADR 0154): recorded at its own time, with no effect
        def changed_nothing
          @backing_store.get("changedNothing")
        end

        def changed_nothing=(value)
          @backing_store.set("changedNothing", value)
        end

        # What the fact is
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # Whether the keyword Confirmation also lifted an SMS opt-out; null if the proof does not say
        def lifted_refusal
          @backing_store.get("liftedRefusal")
        end

        def lifted_refusal=(value)
          @backing_store.set("liftedRefusal", value)
        end

        # The message whose link or button an opt-out used; null when it names none
        def message
          @backing_store.get("message")
        end

        def message=(value)
          @backing_store.set("message", value)
        end

        # When it occurred
        def occurred_at
          @backing_store.get("occurredAt")
        end

        def occurred_at=(value)
          @backing_store.set("occurredAt", value)
        end

        # How a Confirmation was obtained; null on every other kind
        def provenance
          @backing_store.get("provenance")
        end

        def provenance=(value)
          @backing_store.set("provenance", value)
        end

        # How the opt-out was lifted, if the Event records a return origin
        def return_via
          @backing_store.get("returnVia")
        end

        def return_via=(value)
          @backing_store.set("returnVia", value)
        end

        # The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
        def sending_source
          @backing_store.get("sendingSource")
        end

        def sending_source=(value)
          @backing_store.set("sendingSource", value)
        end

        # Where a Confirmation's consent was collected, as an import or the API brought it; null without one
        def source
          @backing_store.get("source")
        end

        def source=(value)
          @backing_store.set("source", value)
        end

        # Why a Destination was suppressed, on a Suppression made or lifted; null on every other kind
        def suppression_reason
          @backing_store.get("suppressionReason")
        end

        def suppression_reason=(value)
          @backing_store.set("suppressionReason", value)
        end

        # Who recorded an Engagement tracking consent; null on every other kind
        def tracking_provenance
          @backing_store.get("trackingProvenance")
        end

        def tracking_provenance=(value)
          @backing_store.set("trackingProvenance", value)
        end

        # How the person stopped, on an opt-out; on a return `api` where the customer's server lifted the opt-out (ADR 0270). Null on every other kind and where the Event does not say
        def via
          @backing_store.get("via")
        end

        def via=(value)
          @backing_store.set("via", value)
        end

        # The consent wording a Confirmation's evidence carries, as an import or the API brought it; null without one
        def wording
          @backing_store.get("wording")
        end

        def wording=(value)
          @backing_store.set("wording", value)
        end

        # Instantiates a new ConsentHistoryEntry and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a consent_history_entry
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          ConsentHistoryEntry.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "brand" => ->(n) { @backing_store.set("brand", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConsentHistoryEntryBrand.create_from_discriminator_value(pn) })) },
            "captured" => ->(n) { @backing_store.set("captured", n.get_boolean_value) },
            "changedNothing" => ->(n) { @backing_store.set("changedNothing", n.get_boolean_value) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::ConsentHistoryKind)) },
            "liftedRefusal" => ->(n) { @backing_store.set("liftedRefusal", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConsentHistoryEntryLiftedRefusal.create_from_discriminator_value(pn) })) },
            "message" => ->(n) { @backing_store.set("message", n.get_object_value(->(pn) { Sphericon::Generated::Models::OptOutMessage.create_from_discriminator_value(pn) })) },
            "occurredAt" => ->(n) { @backing_store.set("occurredAt", n.get_date_time_value) },
            "provenance" => ->(n) { @backing_store.set("provenance", n.get_enum_value(Sphericon::Generated::Models::ConfirmationProvenance)) },
            "returnVia" => ->(n) { @backing_store.set("returnVia", n.get_enum_value(Sphericon::Generated::Models::ConsentReturnVia)) },
            "sendingSource" => ->(n) { @backing_store.set("sendingSource", n.get_object_value(->(pn) { Sphericon::Generated::Models::SendingSource.create_from_discriminator_value(pn) })) },
            "source" => ->(n) { @backing_store.set("source", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConsentHistoryEntrySource.create_from_discriminator_value(pn) })) },
            "suppressionReason" => ->(n) { @backing_store.set("suppressionReason", n.get_enum_value(Sphericon::Generated::Models::SuppressionReason)) },
            "trackingProvenance" => ->(n) { @backing_store.set("trackingProvenance", n.get_enum_value(Sphericon::Generated::Models::EngagementTrackingProvenance)) },
            "via" => ->(n) { @backing_store.set("via", n.get_enum_value(Sphericon::Generated::Models::OptOutVia)) },
            "wording" => ->(n) { @backing_store.set("wording", n.get_object_value(->(pn) { Sphericon::Generated::Models::ConsentHistoryEntryWording.create_from_discriminator_value(pn) })) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("brand", @backing_store.get("brand"))
          writer.write_boolean_value("captured", @backing_store.get("captured"))
          writer.write_boolean_value("changedNothing", @backing_store.get("changedNothing"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_object_value("liftedRefusal", @backing_store.get("liftedRefusal"))
          writer.write_object_value("message", @backing_store.get("message"))
          writer.write_date_time_value("occurredAt", @backing_store.get("occurredAt"))
          writer.write_enum_value("provenance", @backing_store.get("provenance"))
          writer.write_enum_value("returnVia", @backing_store.get("returnVia"))
          writer.write_object_value("sendingSource", @backing_store.get("sendingSource"))
          writer.write_object_value("source", @backing_store.get("source"))
          writer.write_enum_value("suppressionReason", @backing_store.get("suppressionReason"))
          writer.write_enum_value("trackingProvenance", @backing_store.get("trackingProvenance"))
          writer.write_enum_value("via", @backing_store.get("via"))
          writer.write_object_value("wording", @backing_store.get("wording"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
