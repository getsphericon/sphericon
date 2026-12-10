from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .api_token_scope import ApiTokenScope
    from .timestamp import Timestamp

@dataclass
class CreateApiTokenInput(BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The expiresAt property
    expires_at: Optional[Timestamp] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (422).
    name: Optional[str] = None
    # The scopes property
    scopes: Optional[list[ApiTokenScope]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateApiTokenInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateApiTokenInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CreateApiTokenInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .api_token_scope import ApiTokenScope
        from .timestamp import Timestamp

        from .api_token_scope import ApiTokenScope
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "expiresAt": lambda n : setattr(self, 'expires_at', n.get_object_value(Timestamp)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "scopes": lambda n : setattr(self, 'scopes', n.get_collection_of_enum_values(ApiTokenScope)),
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
        writer.write_object_value("expiresAt", self.expires_at)
        writer.write_str_value("name", self.name)
        writer.write_collection_of_enum_values("scopes", self.scopes)
    

