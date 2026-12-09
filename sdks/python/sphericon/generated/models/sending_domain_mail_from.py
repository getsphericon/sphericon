from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .mail_from_status import MailFromStatus
    from .mx_failure_behavior import MxFailureBehavior

@dataclass
class SendingDomainMailFrom(AdditionalDataHolder, BackedModel, Parsable):
    """
    The custom MAIL FROM domain set at SES on the Sending domain's identity
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The custom MAIL FROM domain, e.g. "bounce.mail.acme.com"
    domain: Optional[str] = None
    # What SES does with a send while its MX record fails
    on_mx_failure: Optional[MxFailureBehavior] = None
    # SES's status of it
    status: Optional[MailFromStatus] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingDomainMailFrom:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingDomainMailFrom
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingDomainMailFrom()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .mail_from_status import MailFromStatus
        from .mx_failure_behavior import MxFailureBehavior

        from .mail_from_status import MailFromStatus
        from .mx_failure_behavior import MxFailureBehavior

        fields: dict[str, Callable[[Any], None]] = {
            "domain": lambda n : setattr(self, 'domain', n.get_str_value()),
            "onMxFailure": lambda n : setattr(self, 'on_mx_failure', n.get_enum_value(MxFailureBehavior)),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(MailFromStatus)),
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
        writer.write_str_value("domain", self.domain)
        writer.write_enum_value("onMxFailure", self.on_mx_failure)
        writer.write_enum_value("status", self.status)
        writer.write_additional_data_value(self.additional_data)
    

