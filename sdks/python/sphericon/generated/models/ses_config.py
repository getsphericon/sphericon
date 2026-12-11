from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .ses_configuration_set_name import SesConfigurationSetName
    from .ses_config_access_key_id_last4 import SesConfig_accessKeyIdLast4
    from .ses_config_endpoint import SesConfig_endpoint
    from .ses_config_from_name import SesConfig_fromName
    from .ses_config_kind import SesConfig_kind

@dataclass
class SesConfig(AdditionalDataHolder, BackedModel, Parsable):
    """
    SES config without the secret access key
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Last 4 chars of the access key id, for recognition
    access_key_id_last4: Optional[SesConfig_accessKeyIdLast4] = None
    # The SES configuration set every send names; empty when sends go through the account's default pool
    configuration_set: Optional[SesConfigurationSetName] = None
    # True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer
    configuration_set_missing: Optional[bool] = None
    # Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
    endpoint: Optional[SesConfig_endpoint] = None
    # The from property
    from_: Optional[str] = None
    # The fromName property
    from_name: Optional[SesConfig_fromName] = None
    # The kind property
    kind: Optional[SesConfig_kind] = None
    # The region property
    region: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SesConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SesConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SesConfig()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .ses_configuration_set_name import SesConfigurationSetName
        from .ses_config_access_key_id_last4 import SesConfig_accessKeyIdLast4
        from .ses_config_endpoint import SesConfig_endpoint
        from .ses_config_from_name import SesConfig_fromName
        from .ses_config_kind import SesConfig_kind

        from .ses_configuration_set_name import SesConfigurationSetName
        from .ses_config_access_key_id_last4 import SesConfig_accessKeyIdLast4
        from .ses_config_endpoint import SesConfig_endpoint
        from .ses_config_from_name import SesConfig_fromName
        from .ses_config_kind import SesConfig_kind

        fields: dict[str, Callable[[Any], None]] = {
            "accessKeyIdLast4": lambda n : setattr(self, 'access_key_id_last4', n.get_object_value(SesConfig_accessKeyIdLast4)),
            "configurationSet": lambda n : setattr(self, 'configuration_set', n.get_object_value(SesConfigurationSetName)),
            "configurationSetMissing": lambda n : setattr(self, 'configuration_set_missing', n.get_bool_value()),
            "endpoint": lambda n : setattr(self, 'endpoint', n.get_object_value(SesConfig_endpoint)),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "fromName": lambda n : setattr(self, 'from_name', n.get_object_value(SesConfig_fromName)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SesConfig_kind)),
            "region": lambda n : setattr(self, 'region', n.get_str_value()),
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
        writer.write_object_value("accessKeyIdLast4", self.access_key_id_last4)
        writer.write_object_value("configurationSet", self.configuration_set)
        writer.write_bool_value("configurationSetMissing", self.configuration_set_missing)
        writer.write_object_value("endpoint", self.endpoint)
        writer.write_str_value("from", self.from_)
        writer.write_object_value("fromName", self.from_name)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("region", self.region)
        writer.write_additional_data_value(self.additional_data)
    

