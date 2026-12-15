from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_http_header import AutomationHttpHeader
    from .http_action_type import HttpAction_type

@dataclass
class HttpAction(AdditionalDataHolder, BackedModel, Parsable):
    """
    An Action that POSTs a JSON body to a URL (ADR 0039). Its URL, header values and signing secretare secrets: never read back.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Liquid JSON request body: Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped
    body: Optional[str] = None
    # Whether a signing secret is stored
    has_secret: Optional[bool] = None
    # The request headers, only the names are returned
    headers: Optional[list[AutomationHttpHeader]] = None
    # Action id. Send it back on edit so the Action keeps its secrets.
    id: Optional[str] = None
    # The type property
    type: Optional[HttpAction_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> HttpAction:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: HttpAction
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return HttpAction()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_http_header import AutomationHttpHeader
        from .http_action_type import HttpAction_type

        from .automation_http_header import AutomationHttpHeader
        from .http_action_type import HttpAction_type

        fields: dict[str, Callable[[Any], None]] = {
            "body": lambda n : setattr(self, 'body', n.get_str_value()),
            "hasSecret": lambda n : setattr(self, 'has_secret', n.get_bool_value()),
            "headers": lambda n : setattr(self, 'headers', n.get_collection_of_object_values(AutomationHttpHeader)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(HttpAction_type)),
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
        writer.write_str_value("id", self.id)
        writer.write_enum_value("type", self.type)
        writer.write_additional_data_value(self.additional_data)
    

