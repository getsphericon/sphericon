from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entry_policy import EntryPolicy
    from .segment_ref import SegmentRef
    from .segment_trigger_kind import SegmentTrigger_kind
    from .version_number import VersionNumber

@dataclass
class SegmentTrigger(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Trigger that enrolls a Contact when it enters a saved Segment (ADR 0303, ADR 0316). It keeps no copy of the segment: the live version observes the segment version it pinned at Publish, and a draft follows the segment's latest version.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The least time, in whole hours, from the beginning of a contact's previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
    cooldown_hours: Optional[int] = None
    # Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment's beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
    entry_policy: Optional[EntryPolicy] = None
    # The kind property
    kind: Optional[SegmentTrigger_kind] = None
    # The segment the trigger observes, by its live reference
    segment: Optional[SegmentRef] = None
    # The number of the segment version the live version pinned at Publish, the one whose condition decides who enters; null in a draft, which follows the latest version. A newer version of the segment than this one is adopted by publishing the draft
    segment_version: Optional[VersionNumber] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentTrigger:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentTrigger
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentTrigger()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entry_policy import EntryPolicy
        from .segment_ref import SegmentRef
        from .segment_trigger_kind import SegmentTrigger_kind
        from .version_number import VersionNumber

        from .entry_policy import EntryPolicy
        from .segment_ref import SegmentRef
        from .segment_trigger_kind import SegmentTrigger_kind
        from .version_number import VersionNumber

        fields: dict[str, Callable[[Any], None]] = {
            "cooldownHours": lambda n : setattr(self, 'cooldown_hours', n.get_int_value()),
            "entryPolicy": lambda n : setattr(self, 'entry_policy', n.get_enum_value(EntryPolicy)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SegmentTrigger_kind)),
            "segment": lambda n : setattr(self, 'segment', n.get_object_value(SegmentRef)),
            "segmentVersion": lambda n : setattr(self, 'segment_version', n.get_object_value(VersionNumber)),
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
        writer.write_int_value("cooldownHours", self.cooldown_hours)
        writer.write_enum_value("entryPolicy", self.entry_policy)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("segment", self.segment)
        writer.write_object_value("segmentVersion", self.segment_version)
        writer.write_additional_data_value(self.additional_data)
    

