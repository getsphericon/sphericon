from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_http_header import AutomationHttpHeader
    from .http_step_type import HttpStep_type

@dataclass
class HttpStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that POSTs a JSON body to a hook URL (ADR 0039). Its URL, header values and signing secret are secrets: never read back, they read blank, and a blank one written keeps the stored one.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Liquid JSON request body, bound as an email Step's body is
    body: Optional[str] = None
    # Whether a signing secret is stored
    has_secret: Optional[bool] = None
    # The request headers, each with its value blank
    headers: Optional[list[AutomationHttpHeader]] = None
    # The Step's id: send it back on edit so the Step keeps its secrets
    id: Optional[UUID] = None
    # The Step's name, fixed when it is created: later Steps read the response it kept as`http.<name>` (ADR 0161)
    name: Optional[str] = None
    # Signing secret: a secret, blank on a read
    secret: Optional[str] = None
    # The type property
    type: Optional[HttpStep_type] = None
    # Hook URL to POST to: a secret, blank on a read
    url: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> HttpStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: HttpStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return HttpStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_http_header import AutomationHttpHeader
        from .http_step_type import HttpStep_type

        from .automation_http_header import AutomationHttpHeader
        from .http_step_type import HttpStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "body": lambda n : setattr(self, 'body', n.get_str_value()),
            "hasSecret": lambda n : setattr(self, 'has_secret', n.get_bool_value()),
            "headers": lambda n : setattr(self, 'headers', n.get_collection_of_object_values(AutomationHttpHeader)),
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "secret": lambda n : setattr(self, 'secret', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(HttpStep_type)),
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
        writer.write_bool_value("hasSecret", self.has_secret)
        writer.write_collection_of_object_values("headers", self.headers)
        writer.write_uuid_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_str_value("secret", self.secret)
        writer.write_enum_value("type", self.type)
        writer.write_str_value("url", self.url)
        writer.write_additional_data_value(self.additional_data)
    

