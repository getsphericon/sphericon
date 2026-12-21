from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .business_operation_kind import BusinessOperationKind
    from .business_operation_outcome import BusinessOperationOutcome

@dataclass
class BusinessOperation(AdditionalDataHolder, BackedModel, Parsable):
    """
    Safe diagnostic for one operation, in the order received.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The kind property
    kind: Optional[BusinessOperationKind] = None
    # The outcome property
    outcome: Optional[BusinessOperationOutcome] = None
    # When the current object properties were read. Absent for stored occurrence facts.
    properties_as_of: Optional[datetime.datetime] = None
    # A safe reason code for an ignored operation.
    reason: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> BusinessOperation:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: BusinessOperation
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return BusinessOperation()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .business_operation_kind import BusinessOperationKind
        from .business_operation_outcome import BusinessOperationOutcome

        from .business_operation_kind import BusinessOperationKind
        from .business_operation_outcome import BusinessOperationOutcome

        fields: dict[str, Callable[[Any], None]] = {
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(BusinessOperationKind)),
            "outcome": lambda n : setattr(self, 'outcome', n.get_enum_value(BusinessOperationOutcome)),
            "propertiesAsOf": lambda n : setattr(self, 'properties_as_of', n.get_datetime_value()),
            "reason": lambda n : setattr(self, 'reason', n.get_str_value()),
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
        writer.write_enum_value("outcome", self.outcome)
        writer.write_datetime_value("propertiesAsOf", self.properties_as_of)
        writer.write_str_value("reason", self.reason)
        writer.write_additional_data_value(self.additional_data)
    

