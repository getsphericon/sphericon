from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from ...models.email_broadcast_resource import EmailBroadcastResource
    from ...models.sms_broadcast_resource import SmsBroadcastResource
    from ...models.telegram_broadcast_resource import TelegramBroadcastResource

@dataclass
class BroadcastResource(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes EmailBroadcastResource, SmsBroadcastResource, TelegramBroadcastResource
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type EmailBroadcastResource
    email_broadcast_resource: Optional[EmailBroadcastResource] = None
    # Composed type representation for type SmsBroadcastResource
    sms_broadcast_resource: Optional[SmsBroadcastResource] = None
    # Composed type representation for type TelegramBroadcastResource
    telegram_broadcast_resource: Optional[TelegramBroadcastResource] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BroadcastResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BroadcastResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("channel")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = BroadcastResource()
        if mapping_value and mapping_value.casefold() == "email".casefold():
            from ...models.email_broadcast_resource import EmailBroadcastResource

            result.email_broadcast_resource = EmailBroadcastResource()
        elif mapping_value and mapping_value.casefold() == "sms".casefold():
            from ...models.sms_broadcast_resource import SmsBroadcastResource

            result.sms_broadcast_resource = SmsBroadcastResource()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from ...models.telegram_broadcast_resource import TelegramBroadcastResource

            result.telegram_broadcast_resource = TelegramBroadcastResource()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from ...models.email_broadcast_resource import EmailBroadcastResource
        from ...models.sms_broadcast_resource import SmsBroadcastResource
        from ...models.telegram_broadcast_resource import TelegramBroadcastResource

        if self.email_broadcast_resource:
            return self.email_broadcast_resource.get_field_deserializers()
        if self.sms_broadcast_resource:
            return self.sms_broadcast_resource.get_field_deserializers()
        if self.telegram_broadcast_resource:
            return self.telegram_broadcast_resource.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.email_broadcast_resource is not None:
            writer.write_object_value(None, self.email_broadcast_resource)
        elif self.sms_broadcast_resource is not None:
            writer.write_object_value(None, self.sms_broadcast_resource)
        elif self.telegram_broadcast_resource is not None:
            writer.write_object_value(None, self.telegram_broadcast_resource)
    

