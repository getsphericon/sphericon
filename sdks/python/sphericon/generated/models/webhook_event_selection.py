from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .customer_event_selection import CustomerEventSelection
    from .instance_activity_webhook_selection import InstanceActivityWebhookSelection
    from .operational_webhook_selection import OperationalWebhookSelection
    from .system_event_selection import SystemEventSelection

@dataclass
class WebhookEventSelection(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CustomerEventSelection, InstanceActivityWebhookSelection, OperationalWebhookSelection, SystemEventSelection
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CustomerEventSelection
    customer_event_selection: Optional[CustomerEventSelection] = None
    # Composed type representation for type InstanceActivityWebhookSelection
    instance_activity_webhook_selection: Optional[InstanceActivityWebhookSelection] = None
    # Composed type representation for type OperationalWebhookSelection
    operational_webhook_selection: Optional[OperationalWebhookSelection] = None
    # Composed type representation for type SystemEventSelection
    system_event_selection: Optional[SystemEventSelection] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WebhookEventSelection:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WebhookEventSelection
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = WebhookEventSelection()
        if mapping_value and mapping_value.casefold() == "customer".casefold():
            from .customer_event_selection import CustomerEventSelection

            result.customer_event_selection = CustomerEventSelection()
        elif mapping_value and mapping_value.casefold() == "instanceActivity".casefold():
            from .instance_activity_webhook_selection import InstanceActivityWebhookSelection

            result.instance_activity_webhook_selection = InstanceActivityWebhookSelection()
        elif mapping_value and mapping_value.casefold() == "operational".casefold():
            from .operational_webhook_selection import OperationalWebhookSelection

            result.operational_webhook_selection = OperationalWebhookSelection()
        elif mapping_value and mapping_value.casefold() == "system".casefold():
            from .system_event_selection import SystemEventSelection

            result.system_event_selection = SystemEventSelection()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .customer_event_selection import CustomerEventSelection
        from .instance_activity_webhook_selection import InstanceActivityWebhookSelection
        from .operational_webhook_selection import OperationalWebhookSelection
        from .system_event_selection import SystemEventSelection

        if self.customer_event_selection:
            return self.customer_event_selection.get_field_deserializers()
        if self.instance_activity_webhook_selection:
            return self.instance_activity_webhook_selection.get_field_deserializers()
        if self.operational_webhook_selection:
            return self.operational_webhook_selection.get_field_deserializers()
        if self.system_event_selection:
            return self.system_event_selection.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.customer_event_selection is not None:
            writer.write_object_value(None, self.customer_event_selection)
        elif self.instance_activity_webhook_selection is not None:
            writer.write_object_value(None, self.instance_activity_webhook_selection)
        elif self.operational_webhook_selection is not None:
            writer.write_object_value(None, self.operational_webhook_selection)
        elif self.system_event_selection is not None:
            writer.write_object_value(None, self.system_event_selection)
    

