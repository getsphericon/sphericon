from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .http_source_kind import HttpSource_kind

@dataclass
class HttpSource(AdditionalDataHolder, BackedModel, Parsable):
    """
    The JSON object an HTTP step of the Automation answered with, kept by the Enrollment under theHTTP step's name (ADR 0161), whose keys a property test reads. The HTTP step must be one that cancome before the Branch holding the test. Where the Enrollment keeps no body of it (the path neverpassed it, or its body was not a JSON object it could keep), the test fails.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The kind property
    kind: Optional[HttpSource_kind] = None
    # The HTTP step's name
    name: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> HttpSource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: HttpSource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return HttpSource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .http_source_kind import HttpSource_kind

        from .http_source_kind import HttpSource_kind

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(HttpSource_kind)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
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
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("name", self.name)
        writer.write_additional_data_value(self.additional_data)
    

