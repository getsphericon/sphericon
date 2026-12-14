from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .test_send_sender import TestSendSender

@dataclass
class TestSendEmailBroadcastResult(AdditionalDataHolder, BackedModel, Parsable):
    """
    What the Test send of an email broadcast did
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # true when the Integration the broadcast sends through keeps what it is sent (a Test inbox):the preview was captured there, not sent to the address named.
    captured: Optional[bool] = None
    # The From address of the preview: the Workspace's own on a verified Sending domain, or else theSystem sender, which is not the address Contacts will see (ADR 0041). It is the Systemsender's address exactly when `sender` is `system`.
    from_: Optional[str] = None
    # The sender that made the Test send: the System sender, or the Integration the broadcast sends through (ADR 0256)
    sender: Optional[TestSendSender] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TestSendEmailBroadcastResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TestSendEmailBroadcastResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return TestSendEmailBroadcastResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .test_send_sender import TestSendSender

        from .test_send_sender import TestSendSender

        fields: dict[str, Callable[[Any], None]] = {
            "captured": lambda n : setattr(self, 'captured', n.get_bool_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "sender": lambda n : setattr(self, 'sender', n.get_enum_value(TestSendSender)),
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
        writer.write_bool_value("captured", self.captured)
        writer.write_str_value("from", self.from_)
        writer.write_enum_value("sender", self.sender)
        writer.write_additional_data_value(self.additional_data)
    

