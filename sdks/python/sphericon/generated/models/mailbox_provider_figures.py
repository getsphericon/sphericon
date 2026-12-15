from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .mailbox_provider import MailboxProvider
    from .rate_triple import RateTriple

@dataclass
class MailboxProviderFigures(AdditionalDataHolder, BackedModel, Parsable):
    """
    The figures of the email messages sent to one Mailbox provider's domains (ADR 0185), each ratebeside its denominator as a (numerator, denominator, rate) triple, with no volume floor: a smallrow reads as small. Display only: no limit reads a row. The provider is read when the figuresare read, from where the recipient domain's mail goes, so a domain not yet looked up is in therow of its own until it is.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Messages the provider reported bounced, hard, soft or a Sender rejection, over the messages sent
    bounced: Optional[RateTriple] = None
    # Tracked messages a person clicked, over the tracked messages sent (ADR 0120), as the click rate counts them
    clicked: Optional[RateTriple] = None
    # Messages a recipient complained about, whatever the provider
    complained_count: Optional[int] = None
    # Complaints over delivered messages; null on the row of a provider that reports no complaints (only Microsoft's consumer mail and the Yahoo family do), and on the row of the domains not yet looked up, never 0
    complaint_rate: Optional[RateTriple] = None
    # Messages the provider reported delivered over the messages sent
    delivered: Optional[RateTriple] = None
    # The Mailbox provider; null on the row of the domains not yet looked up (and of the messages whose address an Erasure cleared)
    provider: Optional[MailboxProvider] = None
    # Messages handed to the provider whose answer never came (ADR 0245), beside the ones sent: in no rate, as no delivery or bounce of them is known
    unconfirmed_count: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MailboxProviderFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MailboxProviderFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MailboxProviderFigures()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .mailbox_provider import MailboxProvider
        from .rate_triple import RateTriple

        from .mailbox_provider import MailboxProvider
        from .rate_triple import RateTriple

        fields: dict[str, Callable[[Any], None]] = {
            "bounced": lambda n : setattr(self, 'bounced', n.get_object_value(RateTriple)),
            "clicked": lambda n : setattr(self, 'clicked', n.get_object_value(RateTriple)),
            "complainedCount": lambda n : setattr(self, 'complained_count', n.get_int_value()),
            "complaintRate": lambda n : setattr(self, 'complaint_rate', n.get_object_value(RateTriple)),
            "delivered": lambda n : setattr(self, 'delivered', n.get_object_value(RateTriple)),
            "provider": lambda n : setattr(self, 'provider', n.get_enum_value(MailboxProvider)),
            "unconfirmedCount": lambda n : setattr(self, 'unconfirmed_count', n.get_int_value()),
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
        writer.write_object_value("bounced", self.bounced)
        writer.write_object_value("clicked", self.clicked)
        writer.write_int_value("complainedCount", self.complained_count)
        writer.write_object_value("complaintRate", self.complaint_rate)
        writer.write_object_value("delivered", self.delivered)
        writer.write_enum_value("provider", self.provider)
        writer.write_int_value("unconfirmedCount", self.unconfirmed_count)
        writer.write_additional_data_value(self.additional_data)
    

