from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .problem_code import ProblemCode

@dataclass
class FieldProblem(AdditionalDataHolder, BackedModel, Parsable):
    """
    One field of the request a problem is about (ADR 0222)
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Why the field is refused: one value of the error catalog
    code: Optional[ProblemCode] = None
    # A human-readable explanation of this field's refusal
    detail: Optional[str] = None
    # A JSON Pointer (RFC 6901) to the field in the request body: `/name`, `/content/subject`, `/entries/1/name`;an empty string is the body itself
    pointer: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> FieldProblem:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: FieldProblem
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return FieldProblem()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .problem_code import ProblemCode

        from .problem_code import ProblemCode

        fields: dict[str, Callable[[Any], None]] = {
            "code": lambda n : setattr(self, 'code', n.get_enum_value(ProblemCode)),
            "detail": lambda n : setattr(self, 'detail', n.get_str_value()),
            "pointer": lambda n : setattr(self, 'pointer', n.get_str_value()),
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
        writer.write_str_value("detail", self.detail)
        writer.write_str_value("pointer", self.pointer)
        writer.write_additional_data_value(self.additional_data)
    

