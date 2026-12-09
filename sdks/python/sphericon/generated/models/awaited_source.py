from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .awaited_source_kind import AwaitedSource_kind

@dataclass
class AwaitedSource(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Event a Wait for event of the Automation arrived on, kept by the Enrollment under the Waitfor event's name (ADR 0136), whose properties a property test reads. The Wait for event must beone that can come before the Step holding the test. Where the Enrollment keeps no copy of it(the Wait for event timed out, or its path never passed it), the test fails.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The kind property
    kind: Optional[AwaitedSource_kind] = None
    # The Wait for event's name
    name: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AwaitedSource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AwaitedSource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AwaitedSource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .awaited_source_kind import AwaitedSource_kind

        from .awaited_source_kind import AwaitedSource_kind

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AwaitedSource_kind)),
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
    

