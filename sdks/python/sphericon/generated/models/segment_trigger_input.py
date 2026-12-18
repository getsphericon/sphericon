from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .entry_policy import EntryPolicy
    from .segment_trigger_input_kind import SegmentTriggerInput_kind

@dataclass
class SegmentTriggerInput(BackedModel, Parsable):
    """
    Select a saved Segment. Saving the same Segment keeps the reviewed copy unless refreshed.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The least time, in whole hours, from the beginning of a contact's previous enrollment in anautomation to the beginning of the next, under the `again` entry policy: at least one hour
    cooldown_hours: Optional[int] = 1
    from .entry_policy import EntryPolicy

    # Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment's beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
    entry_policy: Optional[EntryPolicy] = EntryPolicy("once")
    # Replace the reviewed audience with the Segment's current Condition and source metadata.
    refresh: Optional[bool] = False
    # The kind property
    kind: Optional[SegmentTriggerInput_kind] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    segment_id: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SegmentTriggerInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SegmentTriggerInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SegmentTriggerInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entry_policy import EntryPolicy
        from .segment_trigger_input_kind import SegmentTriggerInput_kind

        from .entry_policy import EntryPolicy
        from .segment_trigger_input_kind import SegmentTriggerInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "cooldownHours": lambda n : setattr(self, 'cooldown_hours', n.get_int_value()),
            "entryPolicy": lambda n : setattr(self, 'entry_policy', n.get_enum_value(EntryPolicy)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SegmentTriggerInput_kind)),
            "refresh": lambda n : setattr(self, 'refresh', n.get_bool_value()),
            "segmentId": lambda n : setattr(self, 'segment_id', n.get_str_value()),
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
        writer.write_bool_value("refresh", self.refresh)
        writer.write_str_value("segmentId", self.segment_id)
    

