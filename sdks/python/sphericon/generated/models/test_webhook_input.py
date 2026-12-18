from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .webhook_event_selection_input import WebhookEventSelectionInput

@dataclass
class TestWebhookInput(BackedModel, Parsable):
    """
    Request body for sending a sample event to a webhook endpoint
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Event to sample. Select one Channel when narrowing a System sample.
    event_type: Optional[WebhookEventSelectionInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TestWebhookInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TestWebhookInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TestWebhookInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .webhook_event_selection_input import WebhookEventSelectionInput

        from .webhook_event_selection_input import WebhookEventSelectionInput

        fields: dict[str, Callable[[Any], None]] = {
            "eventType": lambda n : setattr(self, 'event_type', n.get_object_value(WebhookEventSelectionInput)),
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
        writer.write_object_value("eventType", self.event_type)
    

