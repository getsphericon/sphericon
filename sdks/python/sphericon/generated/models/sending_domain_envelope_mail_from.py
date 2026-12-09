from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .sending_domain_mail_from import SendingDomainMailFrom

from .sending_domain_mail_from import SendingDomainMailFrom

@dataclass
class SendingDomainEnvelope_mailFrom(SendingDomainMailFrom, Parsable):
    """
    The custom MAIL FROM; null unless `state` is `custom`
    """
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingDomainEnvelope_mailFrom:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingDomainEnvelope_mailFrom
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingDomainEnvelope_mailFrom()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .sending_domain_mail_from import SendingDomainMailFrom

        from .sending_domain_mail_from import SendingDomainMailFrom

        fields: dict[str, Callable[[Any], None]] = {
        }
        super_fields = super().get_field_deserializers()
        fields.update(super_fields)
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        super().serialize(writer)
    

