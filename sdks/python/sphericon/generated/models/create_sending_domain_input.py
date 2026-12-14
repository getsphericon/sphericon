from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .email_address import EmailAddress

@dataclass
class CreateSendingDomainInput(BackedModel, Parsable):
    """
    Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The default `Reply-To` of the domain's mail: one bare address, no display name (ADR 0257). Omitted or null, the domain has none.
    default_reply_to: Optional[EmailAddress] = None
    # DKIM selector; defaults to "sphericon" when omitted
    dkim_selector: Optional[str] = None
    # The domain to authenticate, e.g. "mail.acme.com" (normalized to lowercase ASCII)
    domain: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateSendingDomainInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateSendingDomainInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateSendingDomainInput()
    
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
            "domain": lambda n : setattr(self, 'domain', n.get_str_value()),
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
        writer.write_str_value("domain", self.domain)
    

