from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rate_triple import RateTriple

@dataclass
class SendingDomainRatesResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    Complaint and bounce rates of one Sending domain over a trailing window (ADR 0011).Complaint rate is complaints / deliveries, both to the mailbox providers that report complaints(Outlook.com and the Yahoo family, ADR 0185), undefined while those deliveries are under thevolume floor; bounce rate is hard bounces / sent; sender rejection rate is sender rejections / sent.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Hard bounces over sent
    bounce_rate: Optional[RateTriple] = None
    # The share of the window's deliveries the Complaint rate counts: its deliveries over everydelivery; the rate is null when nothing was delivered
    complaint_coverage: Optional[RateTriple] = None
    # Complaints over deliveries, both to the mailbox providers that report complaints; the rateis null while those deliveries are under the Instance's floor of reporting deliveries
    complaint_rate: Optional[RateTriple] = None
    # The domain the rates are for
    domain: Optional[str] = None
    # Sender rejections over sent, temporary and permanent alike (ADR 0267): mail the receiving siderefused because of the sender or the message, not the address. They are in no bounce rate. Therate is null only when nothing was sent.
    sender_rejection_rate: Optional[RateTriple] = None
    # Sending domain id
    sending_domain_id: Optional[str] = None
    # Trailing window the rates cover, in days
    window_days: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingDomainRatesResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingDomainRatesResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingDomainRatesResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rate_triple import RateTriple

        from .rate_triple import RateTriple

        fields: dict[str, Callable[[Any], None]] = {
            "bounceRate": lambda n : setattr(self, 'bounce_rate', n.get_object_value(RateTriple)),
            "complaintCoverage": lambda n : setattr(self, 'complaint_coverage', n.get_object_value(RateTriple)),
            "complaintRate": lambda n : setattr(self, 'complaint_rate', n.get_object_value(RateTriple)),
            "domain": lambda n : setattr(self, 'domain', n.get_str_value()),
            "senderRejectionRate": lambda n : setattr(self, 'sender_rejection_rate', n.get_object_value(RateTriple)),
            "sendingDomainId": lambda n : setattr(self, 'sending_domain_id', n.get_str_value()),
            "windowDays": lambda n : setattr(self, 'window_days', n.get_int_value()),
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
        writer.write_object_value("bounceRate", self.bounce_rate)
        writer.write_object_value("complaintCoverage", self.complaint_coverage)
        writer.write_object_value("complaintRate", self.complaint_rate)
        writer.write_str_value("domain", self.domain)
        writer.write_object_value("senderRejectionRate", self.sender_rejection_rate)
        writer.write_str_value("sendingDomainId", self.sending_domain_id)
        writer.write_int_value("windowDays", self.window_days)
        writer.write_additional_data_value(self.additional_data)
    

