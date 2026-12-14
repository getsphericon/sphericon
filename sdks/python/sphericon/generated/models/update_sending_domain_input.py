from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_address import EmailAddress

@dataclass
class UpdateSendingDomainInput(BackedModel, Parsable):
    """
    Change a Sending domain. The domain name is immutable; changing the selector moves the DKIMrecord, so the domain becomes unverified until the new record is published. The app has nosuch edit yet, so this body is /api's own.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # New default `Reply-To`: one bare address; `null` clears it. Changing it does not unverify the domain (ADR 0257).
    default_reply_to: Optional[EmailAddress] = None
    # New DKIM selector
    dkim_selector: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateSendingDomainInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateSendingDomainInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateSendingDomainInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .email_address import EmailAddress

        from .email_address import EmailAddress

        fields: dict[str, Callable[[Any], None]] = {
            "defaultReplyTo": lambda n : setattr(self, 'default_reply_to', n.get_object_value(EmailAddress)),
            "dkimSelector": lambda n : setattr(self, 'dkim_selector', n.get_str_value()),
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
        writer.write_object_value("defaultReplyTo", self.default_reply_to)
        writer.write_str_value("dkimSelector", self.dkim_selector)
    

