from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .audit_actor_id import AuditActor_id
    from .audit_actor_kind import AuditActorKind
    from .audit_actor_name import AuditActor_name

@dataclass
class AuditActor(AdditionalDataHolder, BackedModel, Parsable):
    """
    The actor of an Audit entry
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The actor's id (a User id or an API token id); null for the system
    id: Optional[AuditActor_id] = None
    # The kind of actor; a staff member is shown to the customer as "Sphericon staff"
    kind: Optional[AuditActorKind] = None
    # Display name snapshot taken when the entry was written
    name: Optional[AuditActor_name] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AuditActor:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AuditActor
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AuditActor()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .audit_actor_id import AuditActor_id
        from .audit_actor_kind import AuditActorKind
        from .audit_actor_name import AuditActor_name

        from .audit_actor_id import AuditActor_id
        from .audit_actor_kind import AuditActorKind
        from .audit_actor_name import AuditActor_name

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_object_value(AuditActor_id)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AuditActorKind)),
            "name": lambda n : setattr(self, 'name', n.get_object_value(AuditActor_name)),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("name", self.name)
        writer.write_additional_data_value(self.additional_data)
    

