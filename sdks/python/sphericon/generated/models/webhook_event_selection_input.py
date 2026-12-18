from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .customer_webhook_selection_input import CustomerWebhookSelectionInput
    from .instance_activity_webhook_selection_input import InstanceActivityWebhookSelectionInput
    from .operational_webhook_selection_input import OperationalWebhookSelectionInput
    from .system_webhook_selection_input import SystemWebhookSelectionInput

@dataclass
class WebhookEventSelectionInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CustomerWebhookSelectionInput, InstanceActivityWebhookSelectionInput, OperationalWebhookSelectionInput, SystemWebhookSelectionInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CustomerWebhookSelectionInput
    customer_webhook_selection_input: Optional[CustomerWebhookSelectionInput] = None
    # Composed type representation for type InstanceActivityWebhookSelectionInput
    instance_activity_webhook_selection_input: Optional[InstanceActivityWebhookSelectionInput] = None
    # Composed type representation for type OperationalWebhookSelectionInput
    operational_webhook_selection_input: Optional[OperationalWebhookSelectionInput] = None
    # Composed type representation for type SystemWebhookSelectionInput
    system_webhook_selection_input: Optional[SystemWebhookSelectionInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WebhookEventSelectionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WebhookEventSelectionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = WebhookEventSelectionInput()
        if mapping_value and mapping_value.casefold() == "customer".casefold():
            from .customer_webhook_selection_input import CustomerWebhookSelectionInput

            result.customer_webhook_selection_input = CustomerWebhookSelectionInput()
        elif mapping_value and mapping_value.casefold() == "instanceActivity".casefold():
            from .instance_activity_webhook_selection_input import InstanceActivityWebhookSelectionInput

            result.instance_activity_webhook_selection_input = InstanceActivityWebhookSelectionInput()
        elif mapping_value and mapping_value.casefold() == "operational".casefold():
            from .operational_webhook_selection_input import OperationalWebhookSelectionInput

            result.operational_webhook_selection_input = OperationalWebhookSelectionInput()
        elif mapping_value and mapping_value.casefold() == "system".casefold():
            from .system_webhook_selection_input import SystemWebhookSelectionInput

            result.system_webhook_selection_input = SystemWebhookSelectionInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .customer_webhook_selection_input import CustomerWebhookSelectionInput
        from .instance_activity_webhook_selection_input import InstanceActivityWebhookSelectionInput
        from .operational_webhook_selection_input import OperationalWebhookSelectionInput
        from .system_webhook_selection_input import SystemWebhookSelectionInput

        if self.customer_webhook_selection_input:
            return self.customer_webhook_selection_input.get_field_deserializers()
        if self.instance_activity_webhook_selection_input:
            return self.instance_activity_webhook_selection_input.get_field_deserializers()
        if self.operational_webhook_selection_input:
            return self.operational_webhook_selection_input.get_field_deserializers()
        if self.system_webhook_selection_input:
            return self.system_webhook_selection_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.customer_webhook_selection_input is not None:
            writer.write_object_value(None, self.customer_webhook_selection_input)
        elif self.instance_activity_webhook_selection_input is not None:
            writer.write_object_value(None, self.instance_activity_webhook_selection_input)
        elif self.operational_webhook_selection_input is not None:
            writer.write_object_value(None, self.operational_webhook_selection_input)
        elif self.system_webhook_selection_input is not None:
            writer.write_object_value(None, self.system_webhook_selection_input)
    

