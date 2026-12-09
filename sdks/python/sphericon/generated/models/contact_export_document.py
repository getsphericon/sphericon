from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_export_broadcast_recipient import ContactExportBroadcastRecipient
    from .contact_export_confirmation import ContactExportConfirmation
    from .contact_export_contact import ContactExportContact
    from .contact_export_event import ContactExportEvent
    from .contact_export_outbound_message import ContactExportOutboundMessage
    from .contact_export_suppression import ContactExportSuppression
    from .contact_export_tag import ContactExportTag
    from .contact_export_unsubscribe import ContactExportUnsubscribe
    from .contact_export_visitor import ContactExportVisitor

@dataclass
class ContactExportDocument(AdditionalDataHolder, BackedModel, Parsable):
    """
    Everything held about one contact (subject access, GDPR Art. 15/20). Thedownload is this document streamed member by member; rendered message bodiesare never part of it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The contact's recipient rows in broadcasts
    broadcast_recipients: Optional[list[ContactExportBroadcastRecipient]] = None
    # Confirmations for the contact's addresses
    confirmations: Optional[list[ContactExportConfirmation]] = None
    # The contact
    contact: Optional[ContactExportContact] = None
    # All events of the contact and its visitors
    events: Optional[list[ContactExportEvent]] = None
    # Delivery metadata of messages sent to the contact's addresses
    outbound_messages: Optional[list[ContactExportOutboundMessage]] = None
    # Suppressions for the contact's addresses
    suppressions: Optional[list[ContactExportSuppression]] = None
    # Tags the contact carries
    tags: Optional[list[ContactExportTag]] = None
    # Opt-outs for the contact's addresses
    unsubscribes: Optional[list[ContactExportUnsubscribe]] = None
    # Visitors bound to the contact
    visitors: Optional[list[ContactExportVisitor]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportDocument:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportDocument
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactExportDocument()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_export_broadcast_recipient import ContactExportBroadcastRecipient
        from .contact_export_confirmation import ContactExportConfirmation
        from .contact_export_contact import ContactExportContact
        from .contact_export_event import ContactExportEvent
        from .contact_export_outbound_message import ContactExportOutboundMessage
        from .contact_export_suppression import ContactExportSuppression
        from .contact_export_tag import ContactExportTag
        from .contact_export_unsubscribe import ContactExportUnsubscribe
        from .contact_export_visitor import ContactExportVisitor

        from .contact_export_broadcast_recipient import ContactExportBroadcastRecipient
        from .contact_export_confirmation import ContactExportConfirmation
        from .contact_export_contact import ContactExportContact
        from .contact_export_event import ContactExportEvent
        from .contact_export_outbound_message import ContactExportOutboundMessage
        from .contact_export_suppression import ContactExportSuppression
        from .contact_export_tag import ContactExportTag
        from .contact_export_unsubscribe import ContactExportUnsubscribe
        from .contact_export_visitor import ContactExportVisitor

        fields: dict[str, Callable[[Any], None]] = {
            "broadcastRecipients": lambda n : setattr(self, 'broadcast_recipients', n.get_collection_of_object_values(ContactExportBroadcastRecipient)),
            "confirmations": lambda n : setattr(self, 'confirmations', n.get_collection_of_object_values(ContactExportConfirmation)),
            "contact": lambda n : setattr(self, 'contact', n.get_object_value(ContactExportContact)),
            "events": lambda n : setattr(self, 'events', n.get_collection_of_object_values(ContactExportEvent)),
            "outboundMessages": lambda n : setattr(self, 'outbound_messages', n.get_collection_of_object_values(ContactExportOutboundMessage)),
            "suppressions": lambda n : setattr(self, 'suppressions', n.get_collection_of_object_values(ContactExportSuppression)),
            "tags": lambda n : setattr(self, 'tags', n.get_collection_of_object_values(ContactExportTag)),
            "unsubscribes": lambda n : setattr(self, 'unsubscribes', n.get_collection_of_object_values(ContactExportUnsubscribe)),
            "visitors": lambda n : setattr(self, 'visitors', n.get_collection_of_object_values(ContactExportVisitor)),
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
        writer.write_collection_of_object_values("broadcastRecipients", self.broadcast_recipients)
        writer.write_collection_of_object_values("confirmations", self.confirmations)
        writer.write_object_value("contact", self.contact)
        writer.write_collection_of_object_values("events", self.events)
        writer.write_collection_of_object_values("outboundMessages", self.outbound_messages)
        writer.write_collection_of_object_values("suppressions", self.suppressions)
        writer.write_collection_of_object_values("tags", self.tags)
        writer.write_collection_of_object_values("unsubscribes", self.unsubscribes)
        writer.write_collection_of_object_values("visitors", self.visitors)
        writer.write_additional_data_value(self.additional_data)
    

