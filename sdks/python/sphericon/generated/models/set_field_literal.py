from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .set_field_literal_kind import SetFieldLiteral_kind

@dataclass
class SetFieldLiteral(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Set field's literal: a JSON value the Custom field's type reads. A boolean field reads aboolean, a number field a number, a string field a string and a datetime field a string in anISO form; a value of another type, an object, a list and null are refused on save.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The kind property
    kind: Optional[SetFieldLiteral_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldLiteral:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldLiteral
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SetFieldLiteral()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .set_field_literal_kind import SetFieldLiteral_kind

        from .set_field_literal_kind import SetFieldLiteral_kind

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SetFieldLiteral_kind)),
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
        writer.write_additional_data_value(self.additional_data)
    

