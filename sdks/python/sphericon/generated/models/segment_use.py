from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .broadcast_channel import BroadcastChannel
    from .used_by_kind import UsedByKind

@dataclass
class SegmentUse(AdditionalDataHolder, BackedModel, Parsable):
    """
    One armed use of a segment (ADR 0316): the version it pinned stays its audience until the use is disarmed or adopts a newer one
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The channel of a broadcast; null for an automation and an on-site form
    channel: Optional[BroadcastChannel] = None
    # The id of the broadcast, automation or on-site form, by its kind
    id: Optional[str] = None
    # What kind of use this is: a scheduled or sending `broadcast`, an active `automation` whose live version starts when a contact enters the segment, or a published `onsiteForm` whose audience is in or outside the segment. No other kind is a use
    kind: Optional[UsedByKind] = None
    # The name of the broadcast, automation or on-site form
    name: Optional[str] = None
    # The number of the segment version the use pinned
    segment_version: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentUse:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentUse
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentUse()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .broadcast_channel import BroadcastChannel
        from .used_by_kind import UsedByKind

        from .broadcast_channel import BroadcastChannel
        from .used_by_kind import UsedByKind

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(BroadcastChannel)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(UsedByKind)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "segmentVersion": lambda n : setattr(self, 'segment_version', n.get_int_value()),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("id", self.id)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("name", self.name)
        writer.write_int_value("segmentVersion", self.segment_version)
        writer.write_additional_data_value(self.additional_data)
    

