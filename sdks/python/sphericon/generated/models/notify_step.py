from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .notify_step_type import NotifyStep_type

@dataclass
class NotifyStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that mails chosen Members of the Workspace a Notice about the Contact, from the System sender, in a fixed frame that names the Automation, the Contact and links to the Contact (ADR 0125). It is a Rule's Notify Action with the Step's id beside it. The Notice is queued with the Enrollment's move and delivered off it: an exit right after the Step cannot recall it and a failed delivery never fails the Enrollment. Over the Workspace's hourly cap, with no Member left or with no System sender, the Step is skipped with `notify_cap`, `no_members` or `no_system_sender`; where the text cannot be rendered with the Contact's data (it goes past what a render may do), with `render_failed`. The Enrollment goes on in every case.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Step's id
    id: Optional[UUID] = None
    # The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
    membership_ids: Optional[list[str]] = None
    # The author's text, Liquid in plain text that names the Contact's fields and `event`
    text: Optional[str] = None
    # The type property
    type: Optional[NotifyStep_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> NotifyStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: NotifyStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return NotifyStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .notify_step_type import NotifyStep_type

        from .notify_step_type import NotifyStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "membershipIds": lambda n : setattr(self, 'membership_ids', n.get_collection_of_primitive_values(str)),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(NotifyStep_type)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_collection_of_primitive_values("membershipIds", self.membership_ids)
        writer.write_str_value("text", self.text)
        writer.write_enum_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

