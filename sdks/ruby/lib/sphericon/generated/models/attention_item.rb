# frozen_string_literal: true

require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # One current item in the Workspace's Needs attention report.
      class AttentionItem
        include MicrosoftKiotaAbstractions::Parsable
        include MicrosoftKiotaAbstractions::BackedModel
        include MicrosoftKiotaAbstractions::AdditionalDataHolder

        # The Sending domain, the rate and the counts behind a `deliverabilityWarning` item, one item per Sending domain and rate.
        def abuse
          @backing_store.get("abuse")
        end

        def abuse=(value)
          @backing_store.set("abuse", value)
        end

        # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
        def additional_data
          @backing_store.get("AdditionalData")
        end

        def additional_data=(value)
          @backing_store.set("AdditionalData", value)
        end

        # Automations whose quiet Triggers are explained by this Quiet Event source (ADR 0164).
        def affected_automations
          @backing_store.get("affectedAutomations")
        end

        def affected_automations=(value)
          @backing_store.set("affectedAutomations", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, set on a `broadcastHeld` item whose Broadcast is held for them only.
        def bounces
          @backing_store.get("bounces")
        end

        def bounces=(value)
          @backing_store.set("bounces", value)
        end

        # The figures of an SMS broadcast held for repeated content refusals (ADR 0290).
        def content_refusals
          @backing_store.get("contentRefusals")
        end

        def content_refusals=(value)
          @backing_store.set("contentRefusals", value)
        end

        # How many the item stands for: failed runs of an Automation, the estimated audience of a `scheduledBroadcastOverSendCap` Broadcast, the Sender rejections of a `mailboxProviderRejectsSendingDomain` item, 1 for every other kind.
        def count
          @backing_store.get("count")
        end

        def count=(value)
          @backing_store.set("count", value)
        end

        # The reason a broadcast is held or an automation cannot send.
        def hold_reason
          @backing_store.get("holdReason")
        end

        def hold_reason=(value)
          @backing_store.set("holdReason", value)
        end

        # What a Needs attention item is about
        def kind
          @backing_store.get("kind")
        end

        def kind=(value)
          @backing_store.set("kind", value)
        end

        # The Mailbox provider that rejects the Sending domain's mail, set on a `mailboxProviderRejectsSendingDomain` item only.
        def mailbox_provider
          @backing_store.get("mailboxProvider")
        end

        def mailbox_provider=(value)
          @backing_store.set("mailboxProvider", value)
        end

        # The affected object, null when the console's item has no individual object.
        def object
          @backing_store.get("object")
        end

        def object=(value)
          @backing_store.set("object", value)
        end

        # What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
        def severity
          @backing_store.get("severity")
        end

        def severity=(value)
          @backing_store.set("severity", value)
        end

        # When the problem began, when known.
        def since
          @backing_store.get("since")
        end

        def since=(value)
          @backing_store.set("since", value)
        end

        # The most frequent enhanced status code of the rejections, set on a `mailboxProviderRejectsSendingDomain` item only. The provider's answer is left out: it can quote the recipient's address.
        def status_code
          @backing_store.get("statusCode")
        end

        def status_code=(value)
          @backing_store.set("statusCode", value)
        end

        # The Import stream a `connectionImportStreamNotOffered` item is about, by its stable identifier
        def stream_id
          @backing_store.get("streamId")
        end

        def stream_id=(value)
          @backing_store.set("streamId", value)
        end

        # The name the adapter's manifest last gave that Import stream
        def stream_name
          @backing_store.get("streamName")
        end

        def stream_name=(value)
          @backing_store.set("streamName", value)
        end

        # The topic a `connectionTopicNotOffered` item is about, by its stable identifier
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # The name the adapter's manifest last gave that topic
        def topic_name
          @backing_store.get("topicName")
        end

        def topic_name=(value)
          @backing_store.set("topicName", value)
        end

        # Instantiates a new AttentionItem and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a attention_item
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          AttentionItem.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "abuse" => ->(n) { @backing_store.set("abuse", n.get_object_value(->(pn) { Sphericon::Generated::Models::AbuseWarning.create_from_discriminator_value(pn) })) },
            "affectedAutomations" => ->(n) { @backing_store.set("affectedAutomations", n.get_collection_of_object_values(->(pn) { Sphericon::Generated::Models::AttentionAutomationObject.create_from_discriminator_value(pn) })) },
            "bounces" => ->(n) { @backing_store.set("bounces", n.get_object_value(->(pn) { Sphericon::Generated::Models::AttentionBounces.create_from_discriminator_value(pn) })) },
            "contentRefusals" => ->(n) { @backing_store.set("contentRefusals", n.get_object_value(->(pn) { Sphericon::Generated::Models::AttentionContentRefusals.create_from_discriminator_value(pn) })) },
            "count" => ->(n) { @backing_store.set("count", n.get_number_value) },
            "holdReason" => ->(n) { @backing_store.set("holdReason", n.get_enum_value(Sphericon::Generated::Models::HoldReason)) },
            "kind" => ->(n) { @backing_store.set("kind", n.get_enum_value(Sphericon::Generated::Models::AttentionKind)) },
            "mailboxProvider" => ->(n) { @backing_store.set("mailboxProvider", n.get_enum_value(Sphericon::Generated::Models::MailboxProvider)) },
            "object" => ->(n) { @backing_store.set("object", n.get_object_value(->(pn) { Sphericon::Generated::Models::AttentionObject.create_from_discriminator_value(pn) })) },
            "severity" => ->(n) { @backing_store.set("severity", n.get_enum_value(Sphericon::Generated::Models::AttentionSeverity)) },
            "since" => ->(n) { @backing_store.set("since", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "statusCode" => ->(n) { @backing_store.set("statusCode", n.get_object_value(->(pn) { Sphericon::Generated::Models::AttentionItemStatusCode.create_from_discriminator_value(pn) })) },
            "streamId" => ->(n) { @backing_store.set("streamId", n.get_string_value) },
            "streamName" => ->(n) { @backing_store.set("streamName", n.get_string_value) },
            "topicId" => ->(n) { @backing_store.set("topicId", n.get_string_value) },
            "topicName" => ->(n) { @backing_store.set("topicName", n.get_string_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("abuse", @backing_store.get("abuse"))
          writer.write_collection_of_object_values("affectedAutomations", @backing_store.get("affectedAutomations"))
          writer.write_object_value("bounces", @backing_store.get("bounces"))
          writer.write_object_value("contentRefusals", @backing_store.get("contentRefusals"))
          writer.write_number_value("count", @backing_store.get("count"))
          writer.write_enum_value("holdReason", @backing_store.get("holdReason"))
          writer.write_enum_value("kind", @backing_store.get("kind"))
          writer.write_enum_value("mailboxProvider", @backing_store.get("mailboxProvider"))
          writer.write_object_value("object", @backing_store.get("object"))
          writer.write_enum_value("severity", @backing_store.get("severity"))
          writer.write_object_value("since", @backing_store.get("since"))
          writer.write_object_value("statusCode", @backing_store.get("statusCode"))
          writer.write_string_value("streamId", @backing_store.get("streamId"))
          writer.write_string_value("streamName", @backing_store.get("streamName"))
          writer.write_string_value("topicId", @backing_store.get("topicId"))
          writer.write_string_value("topicName", @backing_store.get("topicName"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
