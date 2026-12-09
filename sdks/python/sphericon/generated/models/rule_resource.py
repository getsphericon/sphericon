from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_resource_draft import RuleResource_draft
    from .rule_resource_live import RuleResource_live
    from .rule_status import RuleStatus

@dataclass
class RuleResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Rule: a stateless reaction to an Event. When any of its Trigger events is recorded for aContact and its condition holds, its Actions run at once, in order. Its definition is versioned(ADR 0065): an edit writes the draft, and publishing, a separate send-class operation, makes itlive. Created Rules are inactive.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the Rule last became active by Publish. It acts only on Events recorded after it.
    activated_at: Optional[str] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept.
    discarded_at: Optional[str] = None
    # Unpublished changes, the one version above live; null when there are none
    draft: Optional[RuleResource_draft] = None
    # Unique identifier
    id: Optional[str] = None
    # What the Rule does now; null until it is first published
    live: Optional[RuleResource_live] = None
    # Rule name
    name: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it
    revision: Optional[int] = None
    # Lifecycle status
    status: Optional[RuleStatus] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_resource_draft import RuleResource_draft
        from .rule_resource_live import RuleResource_live
        from .rule_status import RuleStatus

        from .rule_resource_draft import RuleResource_draft
        from .rule_resource_live import RuleResource_live
        from .rule_status import RuleStatus

        fields: dict[str, Callable[[Any], None]] = {
            "activatedAt": lambda n : setattr(self, 'activated_at', n.get_str_value()),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "discardedAt": lambda n : setattr(self, 'discarded_at', n.get_str_value()),
            "draft": lambda n : setattr(self, 'draft', n.get_object_value(RuleResource_draft)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "live": lambda n : setattr(self, 'live', n.get_object_value(RuleResource_live)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(RuleStatus)),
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
        writer.write_str_value("activatedAt", self.activated_at)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_str_value("discardedAt", self.discarded_at)
        writer.write_object_value("draft", self.draft)
        writer.write_str_value("id", self.id)
        writer.write_object_value("live", self.live)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_enum_value("status", self.status)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

