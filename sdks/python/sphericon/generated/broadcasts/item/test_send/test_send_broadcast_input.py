from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from ....models.test_send_email_broadcast_input import TestSendEmailBroadcastInput
    from ....models.test_send_sms_broadcast_input import TestSendSmsBroadcastInput

@dataclass
class TestSendBroadcastInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes TestSendEmailBroadcastInput, TestSendSmsBroadcastInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type TestSendEmailBroadcastInput
    test_send_email_broadcast_input: Optional[TestSendEmailBroadcastInput] = None
    # Composed type representation for type TestSendSmsBroadcastInput
    test_send_sms_broadcast_input: Optional[TestSendSmsBroadcastInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TestSendBroadcastInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TestSendBroadcastInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("channel")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = TestSendBroadcastInput()
        if mapping_value and mapping_value.casefold() == "email".casefold():
            from ....models.test_send_email_broadcast_input import TestSendEmailBroadcastInput

            result.test_send_email_broadcast_input = TestSendEmailBroadcastInput()
        elif mapping_value and mapping_value.casefold() == "sms".casefold():
            from ....models.test_send_sms_broadcast_input import TestSendSmsBroadcastInput

            result.test_send_sms_broadcast_input = TestSendSmsBroadcastInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from ....models.test_send_email_broadcast_input import TestSendEmailBroadcastInput
        from ....models.test_send_sms_broadcast_input import TestSendSmsBroadcastInput

        if self.test_send_email_broadcast_input:
            return self.test_send_email_broadcast_input.get_field_deserializers()
        if self.test_send_sms_broadcast_input:
            return self.test_send_sms_broadcast_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.test_send_email_broadcast_input is not None:
            writer.write_object_value(None, self.test_send_email_broadcast_input)
        elif self.test_send_sms_broadcast_input is not None:
            writer.write_object_value(None, self.test_send_sms_broadcast_input)
    

