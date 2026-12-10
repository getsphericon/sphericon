from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .attention_kind import AttentionKind
    from .attention_object import AttentionObject
    from .attention_severity import AttentionSeverity
    from .timestamp import Timestamp

@dataclass
class AttentionItem(AdditionalDataHolder, BackedModel, Parsable):
    """
    One current item in the Workspace's Needs attention report.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # What a Needs attention item is about
    kind: Optional[AttentionKind] = None
    # The affected object, null when the console's item has no individual object.
    object: Optional[AttentionObject] = None
    # What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
    severity: Optional[AttentionSeverity] = None
    # When the problem began, when known.
    since: Optional[Timestamp] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AttentionItem:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AttentionItem
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AttentionItem()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .attention_kind import AttentionKind
        from .attention_object import AttentionObject
        from .attention_severity import AttentionSeverity
        from .timestamp import Timestamp

        from .attention_kind import AttentionKind
        from .attention_object import AttentionObject
        from .attention_severity import AttentionSeverity
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AttentionKind)),
            "object": lambda n : setattr(self, 'object', n.get_object_value(AttentionObject)),
            "severity": lambda n : setattr(self, 'severity', n.get_enum_value(AttentionSeverity)),
            "since": lambda n : setattr(self, 'since', n.get_object_value(Timestamp)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("object", self.object)
        writer.write_enum_value("severity", self.severity)
        writer.write_object_value("since", self.since)
        writer.write_additional_data_value(self.additional_data)
    

