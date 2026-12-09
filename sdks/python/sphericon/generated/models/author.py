from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .author_client import AuthorClient
    from .author_kind import AuthorKind
    from .author_token import AuthorToken
    from .author_user import AuthorUser

@dataclass
class Author(AdditionalDataHolder, BackedModel, Parsable):
    """
    Who wrote a change to an authored object (ADR 0132)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The client of an Agent connection; absent for any other kind
    client: Optional[AuthorClient] = None
    # The author's first write since the object was last approved, or since it was made for an object never approved (a segment, a template)
    first_write_at: Optional[datetime.datetime] = None
    # What wrote it
    kind: Optional[AuthorKind] = None
    # The author's last write
    last_write_at: Optional[datetime.datetime] = None
    # The token: absent for a User in the app
    token: Optional[AuthorToken] = None
    # The User: a User in the app, the User of a Personal token or of an Agent connection; absent for the Workspace's API token
    user: Optional[AuthorUser] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> Author:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: Author
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return Author()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .author_client import AuthorClient
        from .author_kind import AuthorKind
        from .author_token import AuthorToken
        from .author_user import AuthorUser

        from .author_client import AuthorClient
        from .author_kind import AuthorKind
        from .author_token import AuthorToken
        from .author_user import AuthorUser

        fields: dict[str, Callable[[Any], None]] = {
            "client": lambda n : setattr(self, 'client', n.get_object_value(AuthorClient)),
            "firstWriteAt": lambda n : setattr(self, 'first_write_at', n.get_datetime_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AuthorKind)),
            "lastWriteAt": lambda n : setattr(self, 'last_write_at', n.get_datetime_value()),
            "token": lambda n : setattr(self, 'token', n.get_object_value(AuthorToken)),
            "user": lambda n : setattr(self, 'user', n.get_object_value(AuthorUser)),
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
        writer.write_object_value("client", self.client)
        writer.write_datetime_value("firstWriteAt", self.first_write_at)
        writer.write_enum_value("kind", self.kind)
        writer.write_datetime_value("lastWriteAt", self.last_write_at)
        writer.write_object_value("token", self.token)
        writer.write_object_value("user", self.user)
        writer.write_additional_data_value(self.additional_data)
    

