from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .audit_target_id import AuditTarget_id
    from .audit_target_name import AuditTarget_name

@dataclass
class AuditTarget(AdditionalDataHolder, BackedModel, Parsable):
    """
    What an audited change was done to
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The target's id
    id: Optional[AuditTarget_id] = None
    # Name snapshot taken when the entry was written; null for a Contact
    name: Optional[AuditTarget_name] = None
    # Entity type, e.g. membership
    type: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AuditTarget:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AuditTarget
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AuditTarget()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .audit_target_id import AuditTarget_id
        from .audit_target_name import AuditTarget_name

        from .audit_target_id import AuditTarget_id
        from .audit_target_name import AuditTarget_name

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_object_value(AuditTarget_id)),
            "name": lambda n : setattr(self, 'name', n.get_object_value(AuditTarget_name)),
            "type": lambda n : setattr(self, 'type', n.get_str_value()),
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
        writer.write_object_value("id", self.id)
        writer.write_object_value("name", self.name)
        writer.write_str_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

