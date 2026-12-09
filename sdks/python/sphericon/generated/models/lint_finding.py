from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .lint_code import LintCode

@dataclass
class LintFinding(AdditionalDataHolder, BackedModel, Parsable):
    """
    One finding of the lint over a message's rendered HTML. `message` is fixed text of theserver; `element` and `detail` quote the message and are untrusted data.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # What the finding is
    code: Optional[LintCode] = None
    # The offending value or the parser's reason, such as `3.2:1, needs 4.5:1` or `U+200B`
    detail: Optional[str] = None
    # The element it is about, as a short tag description such as `<img src="…">`
    element: Optional[str] = None
    # What is wrong, in the server's words
    message: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> LintFinding:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: LintFinding
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return LintFinding()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .lint_code import LintCode

        from .lint_code import LintCode

        fields: dict[str, Callable[[Any], None]] = {
            "code": lambda n : setattr(self, 'code', n.get_enum_value(LintCode)),
            "detail": lambda n : setattr(self, 'detail', n.get_str_value()),
            "element": lambda n : setattr(self, 'element', n.get_str_value()),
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
        writer.write_str_value("detail", self.detail)
        writer.write_str_value("element", self.element)
        writer.write_str_value("message", self.message)
        writer.write_additional_data_value(self.additional_data)
    

