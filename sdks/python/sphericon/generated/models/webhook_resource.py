from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .api_version import ApiVersion
    from .webhook_disabled_reason import WebhookDisabledReason
    from .webhook_event_selection import WebhookEventSelection
    from .webhook_failure import WebhookFailure

@dataclass
class WebhookResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    Outbound webhook endpoint. The HMAC signing secret is deliberately absent:it is never returned through the external API (view it in the app).
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The version of the API the endpoint was created at and pins (ADR 0222). Each delivery names it inits `Sphericon-Version` header. Only one version exists, so the payload does not depend on it yet:once a second version exists, the payload is shaped by it
    api_version: Optional[ApiVersion] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the endpoint was turned off; absent while it is enabled
    disabled_at: Optional[datetime.datetime] = None
    # Why the endpoint is off; present exactly when `disabledAt` is
    disabled_reason: Optional[WebhookDisabledReason] = None
    # Whether the endpoint receives deliveries: true while it has no `disabledAt`
    enabled: Optional[bool] = None
    # Event selections. An empty filter receives all ordinary live Workspace Events. Operational Events always require explicit selection.
    event_types: Optional[list[WebhookEventSelection]] = None
    # Present while deliveries are failing; cleared by the next 2xx
    failure: Optional[WebhookFailure] = None
    # Unique identifier
    id: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`
    revision: Optional[int] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    # Destination URL events are POSTed to
    url: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WebhookResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WebhookResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WebhookResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .api_version import ApiVersion
        from .webhook_disabled_reason import WebhookDisabledReason
        from .webhook_event_selection import WebhookEventSelection
        from .webhook_failure import WebhookFailure

        from .api_version import ApiVersion
        from .webhook_disabled_reason import WebhookDisabledReason
        from .webhook_event_selection import WebhookEventSelection
        from .webhook_failure import WebhookFailure

        fields: dict[str, Callable[[Any], None]] = {
            "apiVersion": lambda n : setattr(self, 'api_version', n.get_enum_value(ApiVersion)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "disabledAt": lambda n : setattr(self, 'disabled_at', n.get_datetime_value()),
            "disabledReason": lambda n : setattr(self, 'disabled_reason', n.get_enum_value(WebhookDisabledReason)),
            "enabled": lambda n : setattr(self, 'enabled', n.get_bool_value()),
            "eventTypes": lambda n : setattr(self, 'event_types', n.get_collection_of_object_values(WebhookEventSelection)),
            "failure": lambda n : setattr(self, 'failure', n.get_object_value(WebhookFailure)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
            "url": lambda n : setattr(self, 'url', n.get_str_value()),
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
        writer.write_enum_value("apiVersion", self.api_version)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_datetime_value("disabledAt", self.disabled_at)
        writer.write_enum_value("disabledReason", self.disabled_reason)
        writer.write_bool_value("enabled", self.enabled)
        writer.write_collection_of_object_values("eventTypes", self.event_types)
        writer.write_object_value("failure", self.failure)
        writer.write_str_value("id", self.id)
        writer.write_int_value("revision", self.revision)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_str_value("url", self.url)
        writer.write_additional_data_value(self.additional_data)
    

