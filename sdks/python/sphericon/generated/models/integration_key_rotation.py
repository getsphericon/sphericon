from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .integration_resource import IntegrationResource

@dataclass
class IntegrationKeyRotation(AdditionalDataHolder, BackedModel, Parsable):
    """
    A started Key rotation, with the Integration as it stands under the new key
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The id of the rotation, as `keyRotationId`
    id: Optional[str] = None
    # The Integration under its new key: its `hookUrl` is the one to paste into the provider
    integration: Optional[IntegrationResource] = None
    # Until when the previous hook URL keeps accepting callbacks
    previous_key_expires_at: Optional[datetime.datetime] = None
    # When the rotation started
    started_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> IntegrationKeyRotation:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: IntegrationKeyRotation
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return IntegrationKeyRotation()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .integration_resource import IntegrationResource

        from .integration_resource import IntegrationResource

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "integration": lambda n : setattr(self, 'integration', n.get_object_value(IntegrationResource)),
            "previousKeyExpiresAt": lambda n : setattr(self, 'previous_key_expires_at', n.get_datetime_value()),
            "startedAt": lambda n : setattr(self, 'started_at', n.get_datetime_value()),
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
        writer.write_str_value("id", self.id)
        writer.write_object_value("integration", self.integration)
        writer.write_datetime_value("previousKeyExpiresAt", self.previous_key_expires_at)
        writer.write_datetime_value("startedAt", self.started_at)
        writer.write_additional_data_value(self.additional_data)
    

