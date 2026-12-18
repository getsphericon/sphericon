from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entry_policy import EntryPolicy
    from .segment_condition import SegmentCondition
    from .segment_trigger_kind import SegmentTrigger_kind

@dataclass
class SegmentTrigger(AdditionalDataHolder, BackedModel, Parsable):
    """
    A reviewed copy of a saved Segment (ADR 0303).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # A Segment's Condition: the tree of tests a Contact matches
    condition: Optional[SegmentCondition] = None
    # The least time, in whole hours, from the beginning of a contact's previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
    cooldown_hours: Optional[int] = None
    # Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment's beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
    entry_policy: Optional[EntryPolicy] = None
    # The kind property
    kind: Optional[SegmentTrigger_kind] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    segment_id: Optional[str] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
    segment_name: Optional[str] = None
    # The revision of a resource a person edits (ADR 0119), starting at 1: every write of what itshows moves it, a background job's record of its own (a delivery failure, a provider's reading)does not.The resource carries the one of the state it shows, and an update names the one it was made on:a stale one is a 409 with code `revision_changed`, and nothing is written.
    segment_revision: Optional[int] = None
    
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
        from .segment_condition import SegmentCondition
        from .segment_trigger_kind import SegmentTrigger_kind

        from .entry_policy import EntryPolicy
        from .segment_condition import SegmentCondition
        from .segment_trigger_kind import SegmentTrigger_kind

        fields: dict[str, Callable[[Any], None]] = {
            "condition": lambda n : setattr(self, 'condition', n.get_object_value(SegmentCondition)),
            "cooldownHours": lambda n : setattr(self, 'cooldown_hours', n.get_int_value()),
            "entryPolicy": lambda n : setattr(self, 'entry_policy', n.get_enum_value(EntryPolicy)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SegmentTrigger_kind)),
            "segmentId": lambda n : setattr(self, 'segment_id', n.get_str_value()),
            "segmentName": lambda n : setattr(self, 'segment_name', n.get_str_value()),
            "segmentRevision": lambda n : setattr(self, 'segment_revision', n.get_int_value()),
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
        writer.write_object_value("condition", self.condition)
        writer.write_int_value("cooldownHours", self.cooldown_hours)
        writer.write_enum_value("entryPolicy", self.entry_policy)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("segmentId", self.segment_id)
        writer.write_str_value("segmentName", self.segment_name)
        writer.write_int_value("segmentRevision", self.segment_revision)
        writer.write_additional_data_value(self.additional_data)
    

