from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_http_header_input import AutomationHttpHeaderInput
    from .http_step_input_type import HttpStepInput_type

@dataclass
class HttpStepInput(BackedModel, Parsable):
    """
    A Step that POSTs a JSON body to a hook URL, as a request writes it. A secret omitted or blank keeps the stored value of the Step with the same id; a URL with another scheme, host or port asks for the header values and the signing secret again.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Liquid JSON request body: strings JSON-escaped, up to 64 KiB, must render to valid JSON, also with every tag empty
    body: Optional[str] = None
    # Remove the signing secret on save
    clear_secret: Optional[bool] = None
    # Up to 5 request headers
    headers: Optional[list[AutomationHttpHeaderInput]] = None
    # The Step's id; omitted, the Step is given one. Send the id it was read with so the Step keeps its secrets.
    id: Optional[UUID] = None
    # The Step's name, fixed when it is created: later Steps read the response it kept as`http.<name>` (ADR 0161). A save that renames the Step, or gives it a name another HTTP stepor Wait for event of the Automation holds, in any version, is refused, naming the Step.
    name: Optional[str] = None
    # Signing secret, a Standard Webhooks key (base64, optionally prefixed `whsec_`): when set, the request is signed with Standard Webhooks. Omitted or blank, an edited Step keeps the stored secret.
    secret: Optional[str] = None
    # The type property
    type: Optional[HttpStepInput_type] = None
    # Hook URL to POST to, trimmed. Omitted or blank, an edited Step keeps the stored URL. Up to 2 KiB, http or https.
    url: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> HttpStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: HttpStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return HttpStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_http_header_input import AutomationHttpHeaderInput
        from .http_step_input_type import HttpStepInput_type

        from .automation_http_header_input import AutomationHttpHeaderInput
        from .http_step_input_type import HttpStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "body": lambda n : setattr(self, 'body', n.get_str_value()),
            "clearSecret": lambda n : setattr(self, 'clear_secret', n.get_bool_value()),
            "headers": lambda n : setattr(self, 'headers', n.get_collection_of_object_values(AutomationHttpHeaderInput)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "secret": lambda n : setattr(self, 'secret', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(HttpStepInput_type)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_str_value("secret", self.secret)
        writer.write_enum_value("type", self.type)
        writer.write_str_value("url", self.url)
    

