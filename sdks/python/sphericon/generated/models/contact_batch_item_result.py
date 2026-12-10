from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .contact_batch_status import ContactBatchStatus
    from .contact_batch_warning import ContactBatchWarning
    from .problem_details import ProblemDetails

@dataclass
class ContactBatchItemResult(AdditionalDataHolder, BackedModel, Parsable):
    """
    Per-item result of a contacts batch, in request order
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The contact the item resolved to; absent when failed
    contact_id: Optional[str] = None
    # Why a `failed` item was refused, shaped like the problem the item alone would have beenanswered with: its `code`, `status`, `detail` and `errors`, whose pointers are into therequest (`/contacts/1/email`). Null when the item succeeded
    error: Optional[ProblemDetails] = None
    # Zero-based position of the item in the request
    index: Optional[int] = None
    # created or updated on success; failed when the item was rejected
    status: Optional[ContactBatchStatus] = None
    # Traits of the item worth a look; absent when there are none or the item failed
    warnings: Optional[list[ContactBatchWarning]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ContactBatchItemResult:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ContactBatchItemResult
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ContactBatchItemResult()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .contact_batch_status import ContactBatchStatus
        from .contact_batch_warning import ContactBatchWarning
        from .problem_details import ProblemDetails

        from .contact_batch_status import ContactBatchStatus
        from .contact_batch_warning import ContactBatchWarning
        from .problem_details import ProblemDetails

        fields: dict[str, Callable[[Any], None]] = {
            "contactId": lambda n : setattr(self, 'contact_id', n.get_str_value()),
            "error": lambda n : setattr(self, 'error', n.get_object_value(ProblemDetails)),
            "index": lambda n : setattr(self, 'index', n.get_int_value()),
            "status": lambda n : setattr(self, 'status', n.get_enum_value(ContactBatchStatus)),
            "warnings": lambda n : setattr(self, 'warnings', n.get_collection_of_enum_values(ContactBatchWarning)),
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
        writer.write_str_value("contactId", self.contact_id)
        writer.write_object_value("error", self.error)
        writer.write_int_value("index", self.index)
        writer.write_enum_value("status", self.status)
        writer.write_collection_of_enum_values("warnings", self.warnings)
        writer.write_additional_data_value(self.additional_data)
    

