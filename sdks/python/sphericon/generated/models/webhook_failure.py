from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .webhook_error_kind import WebhookErrorKind

@dataclass
class WebhookFailure(AdditionalDataHolder, BackedModel, Parsable):
    """
    The failure state of an endpoint that is currently failing; absent while it is healthy.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Deliveries that failed in a row
    consecutive_failures: Optional[int] = None
    # Kind of the latest failure
    kind: Optional[WebhookErrorKind] = None
    # When the latest delivery failed
    last_failure_at: Optional[datetime.datetime] = None
    # When the current run of failures began
    since: Optional[datetime.datetime] = None
    # HTTP status of the latest failure; present only for kind `http_status`
    status: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WebhookFailure:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WebhookFailure
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WebhookFailure()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .webhook_error_kind import WebhookErrorKind

        from .webhook_error_kind import WebhookErrorKind

        fields: dict[str, Callable[[Any], None]] = {
            "consecutiveFailures": lambda n : setattr(self, 'consecutive_failures', n.get_int_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(WebhookErrorKind)),
            "lastFailureAt": lambda n : setattr(self, 'last_failure_at', n.get_datetime_value()),
            "since": lambda n : setattr(self, 'since', n.get_datetime_value()),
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
        writer.write_int_value("consecutiveFailures", self.consecutive_failures)
        writer.write_enum_value("kind", self.kind)
        writer.write_datetime_value("lastFailureAt", self.last_failure_at)
        writer.write_datetime_value("since", self.since)
        writer.write_int_value("status", self.status)
        writer.write_additional_data_value(self.additional_data)
    

