from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .problem_code import ProblemCode

@dataclass
class ReviewRefusal(AdditionalDataHolder, BackedModel, Parsable):
    """
    One reason Schedule and Send would refuse a broadcast now (ADR 0272): the code, the message and the field at fault they refuse with
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The code Schedule refuses with
    code: Optional[ProblemCode] = None
    # A JSON Pointer (RFC 6901) to the field of the broadcast's body at fault; absent when the refusal is about no one field
    field: Optional[str] = None
    # What is wrong, as Schedule words it
    message: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ReviewRefusal:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ReviewRefusal
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ReviewRefusal()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .problem_code import ProblemCode

        from .problem_code import ProblemCode

        fields: dict[str, Callable[[Any], None]] = {
            "code": lambda n : setattr(self, 'code', n.get_enum_value(ProblemCode)),
            "field": lambda n : setattr(self, 'field', n.get_str_value()),
            "message": lambda n : setattr(self, 'message', n.get_str_value()),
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
        writer.write_enum_value("code", self.code)
        writer.write_str_value("field", self.field)
        writer.write_str_value("message", self.message)
        writer.write_additional_data_value(self.additional_data)
    

