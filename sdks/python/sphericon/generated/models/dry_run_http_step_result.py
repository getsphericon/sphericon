from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_http_error_kind import AutomationHttpErrorKind

@dataclass
class DryRunHttpStepResult(AdditionalDataHolder, BackedModel, Parsable):
    """
    The body rendered for a Contact, or the kind of error that stopped it. Nothing is called.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The rendered, valid JSON body. Absent when errorKind is set.
    body: Optional[str] = None
    # Human-readable detail of the error
    detail: Optional[str] = None
    # Why the body could not be rendered
    error_kind: Optional[AutomationHttpErrorKind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> DryRunHttpStepResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: DryRunHttpStepResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return DryRunHttpStepResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_http_error_kind import AutomationHttpErrorKind

        from .automation_http_error_kind import AutomationHttpErrorKind

        fields: dict[str, Callable[[Any], None]] = {
            "body": lambda n : setattr(self, 'body', n.get_str_value()),
            "detail": lambda n : setattr(self, 'detail', n.get_str_value()),
            "errorKind": lambda n : setattr(self, 'error_kind', n.get_enum_value(AutomationHttpErrorKind)),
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
        writer.write_str_value("detail", self.detail)
        writer.write_enum_value("errorKind", self.error_kind)
        writer.write_additional_data_value(self.additional_data)
    

