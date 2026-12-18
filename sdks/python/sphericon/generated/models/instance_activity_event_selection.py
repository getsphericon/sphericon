from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .instance_activity_action import InstanceActivityAction
    from .instance_activity_event_selection_kind import InstanceActivityEventSelection_kind

@dataclass
class InstanceActivityEventSelection(AdditionalDataHolder, BackedModel, Parsable):
    """
    A trusted activity Event written by the Instance.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Instance activity actions recorded in the Workspace selected by Staff.Only the Instance can write these actions. They enter the Activity Workspace as ordinaryEvents and pass through its usual Rule, Automation and Webhook checks.
    action: Optional[InstanceActivityAction] = None
    # The kind property
    kind: Optional[InstanceActivityEventSelection_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> InstanceActivityEventSelection:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: InstanceActivityEventSelection
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return InstanceActivityEventSelection()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .instance_activity_action import InstanceActivityAction
        from .instance_activity_event_selection_kind import InstanceActivityEventSelection_kind

        from .instance_activity_action import InstanceActivityAction
        from .instance_activity_event_selection_kind import InstanceActivityEventSelection_kind

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_enum_value(InstanceActivityAction)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(InstanceActivityEventSelection_kind)),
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
        writer.write_enum_value("action", self.action)
        writer.write_enum_value("kind", self.kind)
        writer.write_additional_data_value(self.additional_data)
    

