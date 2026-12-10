from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .test_send_sms_broadcast_input_channel import TestSendSmsBroadcastInput_channel

@dataclass
class TestSendSmsBroadcastInput(BackedModel, Parsable):
    """
    Request body for the Test send of an SMS broadcast
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Channel of the broadcast: SMS
    channel: Optional[TestSendSmsBroadcastInput_channel] = None
    # Phone number to send the rendered text to, in international format with its country code (+14155550100); a value that is no such number is a 400
    phone: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TestSendSmsBroadcastInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TestSendSmsBroadcastInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TestSendSmsBroadcastInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .test_send_sms_broadcast_input_channel import TestSendSmsBroadcastInput_channel

        from .test_send_sms_broadcast_input_channel import TestSendSmsBroadcastInput_channel

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(TestSendSmsBroadcastInput_channel)),
            "phone": lambda n : setattr(self, 'phone', n.get_str_value()),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_str_value("phone", self.phone)
    

