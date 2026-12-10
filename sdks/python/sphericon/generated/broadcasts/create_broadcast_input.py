from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from ..models.create_email_broadcast_input import CreateEmailBroadcastInput
    from ..models.create_sms_broadcast_input import CreateSmsBroadcastInput
    from ..models.create_telegram_broadcast_input import CreateTelegramBroadcastInput

@dataclass
class CreateBroadcastInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CreateEmailBroadcastInput, CreateSmsBroadcastInput, CreateTelegramBroadcastInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CreateEmailBroadcastInput
    create_email_broadcast_input: Optional[CreateEmailBroadcastInput] = None
    # Composed type representation for type CreateSmsBroadcastInput
    create_sms_broadcast_input: Optional[CreateSmsBroadcastInput] = None
    # Composed type representation for type CreateTelegramBroadcastInput
    create_telegram_broadcast_input: Optional[CreateTelegramBroadcastInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateBroadcastInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateBroadcastInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("channel")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = CreateBroadcastInput()
        if mapping_value and mapping_value.casefold() == "email".casefold():
            from ..models.create_email_broadcast_input import CreateEmailBroadcastInput

            result.create_email_broadcast_input = CreateEmailBroadcastInput()
        elif mapping_value and mapping_value.casefold() == "sms".casefold():
            from ..models.create_sms_broadcast_input import CreateSmsBroadcastInput

            result.create_sms_broadcast_input = CreateSmsBroadcastInput()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from ..models.create_telegram_broadcast_input import CreateTelegramBroadcastInput

            result.create_telegram_broadcast_input = CreateTelegramBroadcastInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from ..models.create_email_broadcast_input import CreateEmailBroadcastInput
        from ..models.create_sms_broadcast_input import CreateSmsBroadcastInput
        from ..models.create_telegram_broadcast_input import CreateTelegramBroadcastInput

        if self.create_email_broadcast_input:
            return self.create_email_broadcast_input.get_field_deserializers()
        if self.create_sms_broadcast_input:
            return self.create_sms_broadcast_input.get_field_deserializers()
        if self.create_telegram_broadcast_input:
            return self.create_telegram_broadcast_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.create_email_broadcast_input is not None:
            writer.write_object_value(None, self.create_email_broadcast_input)
        elif self.create_sms_broadcast_input is not None:
            writer.write_object_value(None, self.create_sms_broadcast_input)
        elif self.create_telegram_broadcast_input is not None:
            writer.write_object_value(None, self.create_telegram_broadcast_input)
    

