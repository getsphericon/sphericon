from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .within_last_test_kind import WithinLastTest_kind

@dataclass
class WithinLastTest(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of a moment: within the last `days` days up to now, so a moment still to come is notwithin. A moment is read as for the moment test.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The window, in days back from now
    days: Optional[int] = None
    # The kind property
    kind: Optional[WithinLastTest_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WithinLastTest:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WithinLastTest
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WithinLastTest()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .within_last_test_kind import WithinLastTest_kind

        from .within_last_test_kind import WithinLastTest_kind

        fields: dict[str, Callable[[Any], None]] = {
            "days": lambda n : setattr(self, 'days', n.get_int_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(WithinLastTest_kind)),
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
        writer.write_int_value("days", self.days)
        writer.write_enum_value("kind", self.kind)
        writer.write_additional_data_value(self.additional_data)
    

