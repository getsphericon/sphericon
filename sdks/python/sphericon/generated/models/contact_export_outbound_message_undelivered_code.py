from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_export_outbound_message_undelivered_code_member1 import ContactExportOutboundMessage_undeliveredCodeMember1

@dataclass
class ContactExportOutboundMessage_undeliveredCode(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ContactExportOutboundMessage_undeliveredCodeMember1, str
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ContactExportOutboundMessage_undeliveredCodeMember1
    contact_export_outbound_message_undelivered_code_member1: Optional[ContactExportOutboundMessage_undeliveredCodeMember1] = None
    # Composed type representation for type str
    string: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactExportOutboundMessage_undeliveredCode:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactExportOutboundMessage_undeliveredCode
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = ContactExportOutboundMessage_undeliveredCode()
        if string_value := parse_node.get_str_value():
            result.string = string_value
        else:
            from .contact_export_outbound_message_undelivered_code_member1 import ContactExportOutboundMessage_undeliveredCodeMember1

            result.contact_export_outbound_message_undelivered_code_member1 = ContactExportOutboundMessage_undeliveredCodeMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_export_outbound_message_undelivered_code_member1 import ContactExportOutboundMessage_undeliveredCodeMember1

        if self.contact_export_outbound_message_undelivered_code_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.contact_export_outbound_message_undelivered_code_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.string:
            writer.write_str_value(None, self.string)
        else:
            writer.write_object_value(None, self.contact_export_outbound_message_undelivered_code_member1)
    

