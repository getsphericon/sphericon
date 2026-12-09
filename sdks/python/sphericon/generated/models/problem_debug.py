from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class ProblemDebug(AdditionalDataHolder, BackedModel, Parsable):
    """
    What a development server adds to a 500 so the page can show the fault; a productionInstance never sends it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The error that failed the request, or the panic value
    error: Optional[str] = None
    # The HTTP method of the failed request
    method: Optional[str] = None
    # The path of the failed request
    path: Optional[str] = None
    # The request id the server log carries for this request
    request_id: Optional[str] = None
    # The goroutine stack of a panic; absent for an error a handler returned
    stack: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ProblemDebug:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ProblemDebug
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ProblemDebug()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "error": lambda n : setattr(self, 'error', n.get_str_value()),
            "method": lambda n : setattr(self, 'method', n.get_str_value()),
            "path": lambda n : setattr(self, 'path', n.get_str_value()),
            "requestId": lambda n : setattr(self, 'request_id', n.get_str_value()),
            "stack": lambda n : setattr(self, 'stack', n.get_str_value()),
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
        writer.write_str_value("error", self.error)
        writer.write_str_value("method", self.method)
        writer.write_str_value("path", self.path)
        writer.write_str_value("requestId", self.request_id)
        writer.write_str_value("stack", self.stack)
        writer.write_additional_data_value(self.additional_data)
    

