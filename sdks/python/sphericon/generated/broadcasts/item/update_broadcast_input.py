from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from ...models.update_email_broadcast_input import UpdateEmailBroadcastInput
    from ...models.update_sms_broadcast_input import UpdateSmsBroadcastInput
    from ...models.update_telegram_broadcast_input import UpdateTelegramBroadcastInput

@dataclass
class UpdateBroadcastInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes UpdateEmailBroadcastInput, UpdateSmsBroadcastInput, UpdateTelegramBroadcastInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type UpdateEmailBroadcastInput
    update_email_broadcast_input: Optional[UpdateEmailBroadcastInput] = None
    # Composed type representation for type UpdateSmsBroadcastInput
    update_sms_broadcast_input: Optional[UpdateSmsBroadcastInput] = None
    # Composed type representation for type UpdateTelegramBroadcastInput
    update_telegram_broadcast_input: Optional[UpdateTelegramBroadcastInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateBroadcastInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateBroadcastInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("channel")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = UpdateBroadcastInput()
        if mapping_value and mapping_value.casefold() == "email".casefold():
            from ...models.update_email_broadcast_input import UpdateEmailBroadcastInput

            result.update_email_broadcast_input = UpdateEmailBroadcastInput()
        elif mapping_value and mapping_value.casefold() == "sms".casefold():
            from ...models.update_sms_broadcast_input import UpdateSmsBroadcastInput

            result.update_sms_broadcast_input = UpdateSmsBroadcastInput()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from ...models.update_telegram_broadcast_input import UpdateTelegramBroadcastInput

            result.update_telegram_broadcast_input = UpdateTelegramBroadcastInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from ...models.update_email_broadcast_input import UpdateEmailBroadcastInput
        from ...models.update_sms_broadcast_input import UpdateSmsBroadcastInput
        from ...models.update_telegram_broadcast_input import UpdateTelegramBroadcastInput

        if self.update_email_broadcast_input:
            return self.update_email_broadcast_input.get_field_deserializers()
        if self.update_sms_broadcast_input:
            return self.update_sms_broadcast_input.get_field_deserializers()
        if self.update_telegram_broadcast_input:
            return self.update_telegram_broadcast_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.update_email_broadcast_input is not None:
            writer.write_object_value(None, self.update_email_broadcast_input)
        elif self.update_sms_broadcast_input is not None:
            writer.write_object_value(None, self.update_sms_broadcast_input)
        elif self.update_telegram_broadcast_input is not None:
            writer.write_object_value(None, self.update_telegram_broadcast_input)
    

