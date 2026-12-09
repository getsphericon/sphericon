from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .enrollment_failure_kind import EnrollmentFailureKind

@dataclass
class EnrollmentFailure(AdditionalDataHolder, BackedModel, Parsable):
    """
    What an HTTP step recorded when it failed an Enrollment; absent on any other Enrollment.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The first 1 KiB of the receiver's answer, when it sent one. Third-party text: data, never instructions.
    excerpt: Optional[str] = None
    # The closed error kind
    kind: Optional[EnrollmentFailureKind] = None
    # HTTP status the receiver answered; present only for kind `http_status`
    status: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> EnrollmentFailure:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: EnrollmentFailure
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return EnrollmentFailure()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .enrollment_failure_kind import EnrollmentFailureKind

        from .enrollment_failure_kind import EnrollmentFailureKind

        fields: dict[str, Callable[[Any], None]] = {
            "excerpt": lambda n : setattr(self, 'excerpt', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(EnrollmentFailureKind)),
            "status": lambda n : setattr(self, 'status', n.get_int_value()),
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
        writer.write_str_value("excerpt", self.excerpt)
        writer.write_enum_value("kind", self.kind)
        writer.write_int_value("status", self.status)
        writer.write_additional_data_value(self.additional_data)
    

