from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .sms_http_config_kind import SmsHttpConfig_kind

@dataclass
class SmsHttpConfig(AdditionalDataHolder, BackedModel, Parsable):
    """
    SMS over HTTP on the `sms` channel. The configured HTTPS endpoint receives a JSON POST using HTTP Basic authentication.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # HTTP Basic account identifier
    account_id: Optional[str] = None
    # HTTPS translator endpoint
    endpoint: Optional[str] = None
    # Configured sender
    from_: Optional[str] = None
    # The kind property
    kind: Optional[SmsHttpConfig_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SmsHttpConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SmsHttpConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SmsHttpConfig()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .sms_http_config_kind import SmsHttpConfig_kind

        from .sms_http_config_kind import SmsHttpConfig_kind

        fields: dict[str, Callable[[Any], None]] = {
            "accountId": lambda n : setattr(self, 'account_id', n.get_str_value()),
            "endpoint": lambda n : setattr(self, 'endpoint', n.get_str_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SmsHttpConfig_kind)),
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
        writer.write_str_value("accountId", self.account_id)
        writer.write_str_value("endpoint", self.endpoint)
        writer.write_str_value("from", self.from_)
        writer.write_enum_value("kind", self.kind)
        writer.write_additional_data_value(self.additional_data)
    

