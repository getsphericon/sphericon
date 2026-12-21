# frozen_string_literal: true

require "date"
require "microsoft_kiota_abstractions"

module Sphericon
  module Generated
    module Models
      # A broadcast of any Channel, as the list, its shared read and every operation every Channel sharesanswer it (ADR 0210): its Channel, its lifecycle and the figures every Channel reports, withoutits content, which `GET /<channel>-broadcasts/{broadcastId}` answers.
      class BroadcastSummary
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

        # When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived.
        def archived_at
          @backing_store.get("archivedAt")
        end

        def archived_at=(value)
          @backing_store.set("archivedAt", value)
        end

        # Stores model information.
        attr_accessor :backing_store

        # The Channel the broadcast sends on, fixed when it was created
        def channel
          @backing_store.get("channel")
        end

        def channel=(value)
          @backing_store.set("channel", value)
        end

        # Creation timestamp
        def created_at
          @backing_store.get("createdAt")
        end

        def created_at=(value)
          @backing_store.set("createdAt", value)
        end

        # When the broadcast failed
        def failed_at
          @backing_store.get("failedAt")
        end

        def failed_at=(value)
          @backing_store.set("failedAt", value)
        end

        # Why sending is currently held, when it is
        def hold_reason
          @backing_store.get("holdReason")
        end

        def hold_reason=(value)
          @backing_store.set("holdReason", value)
        end

        # Unique identifier
        def id
          @backing_store.get("id")
        end

        def id=(value)
          @backing_store.set("id", value)
        end

        # Internal broadcast name
        def name
          @backing_store.get("name")
        end

        def name=(value)
          @backing_store.set("name", value)
        end

        # The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316).
        def recipients
          @backing_store.get("recipients")
        end

        def recipients=(value)
          @backing_store.set("recipients", value)
        end

        # The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
        def revision
          @backing_store.get("revision")
        end

        def revision=(value)
          @backing_store.set("revision", value)
        end

        # When the broadcast is scheduled to send, or null while it is not scheduled
        def schedule
          @backing_store.get("schedule")
        end

        def schedule=(value)
          @backing_store.set("schedule", value)
        end

        # Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment's own, current one (ADR 0316): a rename shows at once.
        def segment
          @backing_store.get("segment")
        end

        def segment=(value)
          @backing_store.set("segment", value)
        end

        # The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version's condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment's latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one
        def segment_version
          @backing_store.get("segmentVersion")
        end

        def segment_version=(value)
          @backing_store.set("segmentVersion", value)
        end

        # Where the broadcast is in its sending. Broadcasts created here are always drafts.
        def send_state
          @backing_store.get("sendState")
        end

        def send_state=(value)
          @backing_store.set("sendState", value)
        end

        # When the broadcast finished sending
        def sent_at
          @backing_store.get("sentAt")
        end

        def sent_at=(value)
          @backing_store.set("sentAt", value)
        end

        # The delivery figures every Channel reports; the report adds the rest
        def stats
          @backing_store.get("stats")
        end

        def stats=(value)
          @backing_store.set("stats", value)
        end

        # The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
        def topic_id
          @backing_store.get("topicId")
        end

        def topic_id=(value)
          @backing_store.set("topicId", value)
        end

        # The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only.
        def unsent
          @backing_store.get("unsent")
        end

        def unsent=(value)
          @backing_store.set("unsent", value)
        end

        # Last update timestamp
        def updated_at
          @backing_store.get("updatedAt")
        end

        def updated_at=(value)
          @backing_store.set("updatedAt", value)
        end

        # Instantiates a new BroadcastSummary and sets the default values.
        # @return a void
        def initialize
          @backing_store = MicrosoftKiotaAbstractions::BackingStoreFactorySingleton.instance.create_backing_store
          @backing_store.set("AdditionalData", {})
        end

        # Creates a new instance of the appropriate class based on discriminator value
        # @param parse_node The parse node to use to read the discriminator value and create the object
        # @return a broadcast_summary
        def self.create_from_discriminator_value(parse_node)
          raise StandardError, "parse_node cannot be null" if parse_node.nil?

          BroadcastSummary.new
        end

        # The deserialization information for the current model
        # @return a i_dictionary
        def get_field_deserializers
          {
            "archivedAt" => ->(n) { @backing_store.set("archivedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "channel" => ->(n) { @backing_store.set("channel", n.get_enum_value(Sphericon::Generated::Models::BroadcastChannel)) },
            "createdAt" => ->(n) { @backing_store.set("createdAt", n.get_date_time_value) },
            "failedAt" => ->(n) { @backing_store.set("failedAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "holdReason" => ->(n) { @backing_store.set("holdReason", n.get_enum_value(Sphericon::Generated::Models::HoldReason)) },
            "id" => ->(n) { @backing_store.set("id", n.get_string_value) },
            "name" => ->(n) { @backing_store.set("name", n.get_string_value) },
            "recipients" => ->(n) { @backing_store.set("recipients", n.get_number_value) },
            "revision" => ->(n) { @backing_store.set("revision", n.get_number_value) },
            "schedule" => ->(n) { @backing_store.set("schedule", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastSchedule.create_from_discriminator_value(pn) })) },
            "segment" => ->(n) { @backing_store.set("segment", n.get_object_value(->(pn) { Sphericon::Generated::Models::SegmentRef.create_from_discriminator_value(pn) })) },
            "segmentVersion" => ->(n) { @backing_store.set("segmentVersion", n.get_object_value(->(pn) { Sphericon::Generated::Models::VersionNumber.create_from_discriminator_value(pn) })) },
            "sendState" => ->(n) { @backing_store.set("sendState", n.get_enum_value(Sphericon::Generated::Models::BroadcastSendState)) },
            "sentAt" => ->(n) { @backing_store.set("sentAt", n.get_object_value(->(pn) { Sphericon::Generated::Models::Timestamp.create_from_discriminator_value(pn) })) },
            "stats" => ->(n) { @backing_store.set("stats", n.get_object_value(->(pn) { Sphericon::Generated::Models::BroadcastFigures.create_from_discriminator_value(pn) })) },
            "topicId" => ->(n) { @backing_store.set("topicId", n.get_object_value(->(pn) { Sphericon::Generated::Models::EntityId.create_from_discriminator_value(pn) })) },
            "unsent" => ->(n) { @backing_store.set("unsent", n.get_number_value) },
            "updatedAt" => ->(n) { @backing_store.set("updatedAt", n.get_date_time_value) }
          }
        end

        # Serializes information the current object
        # @param writer Serialization writer to use to serialize this model
        # @return a void
        def serialize(writer)
          raise StandardError, "writer cannot be null" if writer.nil?

          writer.write_object_value("archivedAt", @backing_store.get("archivedAt"))
          writer.write_enum_value("channel", @backing_store.get("channel"))
          writer.write_date_time_value("createdAt", @backing_store.get("createdAt"))
          writer.write_object_value("failedAt", @backing_store.get("failedAt"))
          writer.write_enum_value("holdReason", @backing_store.get("holdReason"))
          writer.write_string_value("id", @backing_store.get("id"))
          writer.write_string_value("name", @backing_store.get("name"))
          writer.write_number_value("recipients", @backing_store.get("recipients"))
          writer.write_number_value("revision", @backing_store.get("revision"))
          writer.write_object_value("schedule", @backing_store.get("schedule"))
          writer.write_object_value("segment", @backing_store.get("segment"))
          writer.write_object_value("segmentVersion", @backing_store.get("segmentVersion"))
          writer.write_enum_value("sendState", @backing_store.get("sendState"))
          writer.write_object_value("sentAt", @backing_store.get("sentAt"))
          writer.write_object_value("stats", @backing_store.get("stats"))
          writer.write_object_value("topicId", @backing_store.get("topicId"))
          writer.write_number_value("unsent", @backing_store.get("unsent"))
          writer.write_date_time_value("updatedAt", @backing_store.get("updatedAt"))
          writer.write_additional_data(@backing_store.get("AdditionalData"))
        end
      end
    end
  end
end
