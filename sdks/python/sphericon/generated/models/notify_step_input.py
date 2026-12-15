from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .notify_step_input_type import NotifyStepInput_type

@dataclass
class NotifyStepInput(BackedModel, Parsable):
    """
    A Step that notifies Members, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The Memberships to mail, one to ten, each a Membership of the Workspace, none twice. A Membership that is not the Workspace's is refused, so a draft naming a Member who left must drop them before it is saved again.
    membership_ids: Optional[list[str]] = None
    # The author's text, Liquid in plain text, at most 1,000 characters: it names the Contact's fields and `event` (`event.action`, `event.properties.<key>`). A text that does not parse is refused. Whatever a Contact or an Event supplied is cut to 200 characters in the mail and never a link.
    text: Optional[str] = None
    # The type property
    type: Optional[NotifyStepInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> NotifyStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: NotifyStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return NotifyStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .notify_step_input_type import NotifyStepInput_type

        from .notify_step_input_type import NotifyStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "membershipIds": lambda n : setattr(self, 'membership_ids', n.get_collection_of_primitive_values(str)),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(NotifyStepInput_type)),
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
    

