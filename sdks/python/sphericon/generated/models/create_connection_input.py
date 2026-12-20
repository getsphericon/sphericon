from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_first_sender_input import ConnectionFirstSenderInput
    from .connection_settings import ConnectionSettings

@dataclass
class CreateConnectionInput(BackedModel, Parsable):
    """
    Authorize a Provider account and save its first sender in one write. Later senders of the account are added with `POST /integrations`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Write-only account settings. Field names come from the installed Provider manifest.
    authorization: Optional[ConnectionSettings] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
    name: Optional[str] = None
    # The providerId property
    provider_id: Optional[str] = None
    # The first sender of a new account: a sender whose Connection is the account the request creates.
    sender: Optional[ConnectionFirstSenderInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateConnectionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateConnectionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateConnectionInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_first_sender_input import ConnectionFirstSenderInput
        from .connection_settings import ConnectionSettings

        from .connection_first_sender_input import ConnectionFirstSenderInput
        from .connection_settings import ConnectionSettings

        fields: dict[str, Callable[[Any], None]] = {
            "authorization": lambda n : setattr(self, 'authorization', n.get_object_value(ConnectionSettings)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "providerId": lambda n : setattr(self, 'provider_id', n.get_str_value()),
            "sender": lambda n : setattr(self, 'sender', n.get_object_value(ConnectionFirstSenderInput)),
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
        writer.write_object_value("authorization", self.authorization)
        writer.write_str_value("name", self.name)
        writer.write_str_value("providerId", self.provider_id)
        writer.write_object_value("sender", self.sender)
    

