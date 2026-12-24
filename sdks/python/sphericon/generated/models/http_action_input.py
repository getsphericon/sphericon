from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_http_header_input import AutomationHttpHeaderInput
    from .http_action_input_type import HttpActionInput_type

@dataclass
class HttpActionInput(BackedModel, Parsable):
    """
    An Action that POSTs a JSON body to a URL, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON
    body: Optional[str] = None
    # Remove the signing secret on save
    clear_secret: Optional[bool] = None
    # Up to 5 request headers
    headers: Optional[list[AutomationHttpHeaderInput]] = None
    # Action id. Assigned on save; send it back on edit so the Action keeps its secrets.
    id: Optional[str] = None
    # Signing secret: when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret, unless the URL's scheme, host or port changes.
    secret: Optional[str] = None
    # The type property
    type: Optional[HttpActionInput_type] = None
    # URL to POST to. A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https. A URL with another scheme, host or port asks for the header values and the signing secret again.
    url: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> HttpActionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: HttpActionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return HttpActionInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_http_header_input import AutomationHttpHeaderInput
        from .http_action_input_type import HttpActionInput_type

        from .automation_http_header_input import AutomationHttpHeaderInput
        from .http_action_input_type import HttpActionInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "body": lambda n : setattr(self, 'body', n.get_str_value()),
            "clearSecret": lambda n : setattr(self, 'clear_secret', n.get_bool_value()),
            "headers": lambda n : setattr(self, 'headers', n.get_collection_of_object_values(AutomationHttpHeaderInput)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "secret": lambda n : setattr(self, 'secret', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(HttpActionInput_type)),
            "url": lambda n : setattr(self, 'url', n.get_str_value()),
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
        writer.write_str_value("body", self.body)
        writer.write_bool_value("clearSecret", self.clear_secret)
        writer.write_collection_of_object_values("headers", self.headers)
        writer.write_str_value("id", self.id)
        writer.write_str_value("secret", self.secret)
        writer.write_enum_value("type", self.type)
        writer.write_str_value("url", self.url)
    

