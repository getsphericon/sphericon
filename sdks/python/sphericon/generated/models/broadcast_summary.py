from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .broadcast_channel import BroadcastChannel
    from .broadcast_figures import BroadcastFigures
    from .broadcast_schedule import BroadcastSchedule
    from .broadcast_send_state import BroadcastSendState
    from .entity_id import EntityId
    from .hold_reason import HoldReason
    from .segment_ref import SegmentRef
    from .timestamp import Timestamp
    from .version_number import VersionNumber

@dataclass
class BroadcastSummary(AdditionalDataHolder, BackedModel, Parsable):
    """
    A broadcast of any Channel, as the list, its shared read and every operation every Channel sharesanswer it (ADR 0210): its Channel, its lifecycle and the figures every Channel reports, withoutits content, which `GET /<channel>-broadcasts/{broadcastId}` answers.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the broadcast was archived; null while it is kept. An archived broadcast is read-only until it is unarchived.
    archived_at: Optional[Timestamp] = None
    # The Channel the broadcast sends on, fixed when it was created
    channel: Optional[BroadcastChannel] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the broadcast failed
    failed_at: Optional[Timestamp] = None
    # Why sending is currently held, when it is
    hold_reason: Optional[HoldReason] = None
    # Unique identifier
    id: Optional[str] = None
    # Internal broadcast name
    name: Optional[str] = None
    # The recipients the broadcast would take at the moment it was scheduled: its audience's contacts with a destination on its Channel that is neither suppressed nor unsubscribed (ADR 0149). Answered by Schedule only. It is the count at Schedule, not a promise: recipients are resolved at send time from the pinned segment version (ADR 0316).
    recipients: Optional[int] = None
    # The revision of the state this answer shows (ADR 0119): an update, a change of its segment and Schedule name it
    revision: Optional[int] = None
    # When the broadcast is scheduled to send, or null while it is not scheduled
    schedule: Optional[BroadcastSchedule] = None
    # Segment this broadcast goes to; null while its audience is not chosen, which Schedule refuses (ADR 0202). Once the broadcast leaves draft it pins the segment's latest version (`segmentVersion`), which its recipients are resolved from. The name is the segment's own, current one (ADR 0316): a rename shows at once.
    segment: Optional[SegmentRef] = None
    # The version of its segment the broadcast pinned when it was last scheduled or sent (ADR 0316): its recipients are resolved from that version's condition, so a later edit of the segment changes nothing for it. Null on a draft, which follows the segment's latest version; Unschedule and Cancel to draft drop the pin, and Schedule again, on a scheduled broadcast too, pins the then latest one
    segment_version: Optional[VersionNumber] = None
    # Where the broadcast is in its sending. Broadcasts created here are always drafts.
    send_state: Optional[BroadcastSendState] = None
    # When the broadcast finished sending
    sent_at: Optional[Timestamp] = None
    # The delivery figures every Channel reports; the report adds the rest
    stats: Optional[BroadcastFigures] = None
    # The topic the broadcast belongs to (ADR 0276); null for none. An opt-out of it stops the broadcast's email with an opt-out of all broadcasts, and the broadcast's unsubscribe link leaves the topic. It is chosen while the broadcast is a draft and fixed with its content.
    topic_id: Optional[EntityId] = None
    # The recipients Cancel left unsent: those with no message when it landed (ADR 0150). A message already handed to the provider goes out and is not counted. Answered by Cancel only.
    unsent: Optional[int] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BroadcastSummary:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BroadcastSummary
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BroadcastSummary()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .broadcast_channel import BroadcastChannel
        from .broadcast_figures import BroadcastFigures
        from .broadcast_schedule import BroadcastSchedule
        from .broadcast_send_state import BroadcastSendState
        from .entity_id import EntityId
        from .hold_reason import HoldReason
        from .segment_ref import SegmentRef
        from .timestamp import Timestamp
        from .version_number import VersionNumber

        from .broadcast_channel import BroadcastChannel
        from .broadcast_figures import BroadcastFigures
        from .broadcast_schedule import BroadcastSchedule
        from .broadcast_send_state import BroadcastSendState
        from .entity_id import EntityId
        from .hold_reason import HoldReason
        from .segment_ref import SegmentRef
        from .timestamp import Timestamp
        from .version_number import VersionNumber

        fields: dict[str, Callable[[Any], None]] = {
            "archivedAt": lambda n : setattr(self, 'archived_at', n.get_object_value(Timestamp)),
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(BroadcastChannel)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "failedAt": lambda n : setattr(self, 'failed_at', n.get_object_value(Timestamp)),
            "holdReason": lambda n : setattr(self, 'hold_reason', n.get_enum_value(HoldReason)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "recipients": lambda n : setattr(self, 'recipients', n.get_int_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "schedule": lambda n : setattr(self, 'schedule', n.get_object_value(BroadcastSchedule)),
            "segment": lambda n : setattr(self, 'segment', n.get_object_value(SegmentRef)),
            "segmentVersion": lambda n : setattr(self, 'segment_version', n.get_object_value(VersionNumber)),
            "sendState": lambda n : setattr(self, 'send_state', n.get_enum_value(BroadcastSendState)),
            "sentAt": lambda n : setattr(self, 'sent_at', n.get_object_value(Timestamp)),
            "stats": lambda n : setattr(self, 'stats', n.get_object_value(BroadcastFigures)),
            "topicId": lambda n : setattr(self, 'topic_id', n.get_object_value(EntityId)),
            "unsent": lambda n : setattr(self, 'unsent', n.get_int_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
        }
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        writer.write_object_value("archivedAt", self.archived_at)
        writer.write_enum_value("channel", self.channel)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("failedAt", self.failed_at)
        writer.write_enum_value("holdReason", self.hold_reason)
        writer.write_str_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_int_value("recipients", self.recipients)
        writer.write_int_value("revision", self.revision)
        writer.write_object_value("schedule", self.schedule)
        writer.write_object_value("segment", self.segment)
        writer.write_object_value("segmentVersion", self.segment_version)
        writer.write_enum_value("sendState", self.send_state)
        writer.write_object_value("sentAt", self.sent_at)
        writer.write_object_value("stats", self.stats)
        writer.write_object_value("topicId", self.topic_id)
        writer.write_int_value("unsent", self.unsent)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

