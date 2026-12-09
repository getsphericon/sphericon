from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_resource_draft import AutomationResource_draft
    from .automation_resource_live import AutomationResource_live
    from .automation_status import AutomationStatus

@dataclass
class AutomationResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    An Automation: an event-triggered, ordered sequence of steps. Edits write a draft beside thelive version, and only publishing (a send-class operation) changes what it does. Createdautomations are always inactive, with the definition as their draft.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the automation was archived; null while it is kept
    archived_at: Optional[str] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # Unpublished changes, the one version above live; null when there are none
    draft: Optional[AutomationResource_draft] = None
    # Unique identifier
    id: Optional[str] = None
    # What it does now: the version new enrollments begin on; null until first published
    live: Optional[AutomationResource_live] = None
    # Automation name
    name: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it
    revision: Optional[int] = None
    # Lifecycle status
    status: Optional[AutomationStatus] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_resource_draft import AutomationResource_draft
        from .automation_resource_live import AutomationResource_live
        from .automation_status import AutomationStatus

        from .automation_resource_draft import AutomationResource_draft
        from .automation_resource_live import AutomationResource_live
        from .automation_status import AutomationStatus

        fields: dict[str, Callable[[Any], None]] = {
            "archivedAt": lambda n : setattr(self, 'archived_at', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "draft": lambda n : setattr(self, 'draft', n.get_object_value(AutomationResource_draft)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "live": lambda n : setattr(self, 'live', n.get_object_value(AutomationResource_live)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(AutomationStatus)),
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
        writer.write_str_value("archivedAt", self.archived_at)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("draft", self.draft)
        writer.write_str_value("id", self.id)
        writer.write_object_value("live", self.live)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_enum_value("status", self.status)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

