from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .ses_compatible_config_access_key_id_last4 import SesCompatibleConfig_accessKeyIdLast4
    from .ses_compatible_config_from_name import SesCompatibleConfig_fromName
    from .ses_compatible_config_kind import SesCompatibleConfig_kind
    from .ses_configuration_set_name import SesConfigurationSetName

@dataclass
class SesCompatibleConfig(AdditionalDataHolder, BackedModel, Parsable):
    """
    An SES-compatible service's config without the secret access key
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Last 4 chars of the access key id, for recognition
    access_key_id_last4: Optional[SesCompatibleConfig_accessKeyIdLast4] = None
    # The SES configuration set every send names; empty when sends go through the account's default pool
    configuration_set: Optional[SesConfigurationSetName] = None
    # True when SES said, at the last save, that it has no configuration set of that name: SES refuses every message that names it, and a refused message is not sent again, until the set exists. False when no set is named or SES did not answer
    configuration_set_missing: Optional[bool] = None
    # The service's API endpoint
    endpoint: Optional[str] = None
    # The from property
    from_: Optional[str] = None
    # The fromName property
    from_name: Optional[SesCompatibleConfig_fromName] = None
    # The kind property
    kind: Optional[SesCompatibleConfig_kind] = None
    # The region property
    region: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SesCompatibleConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SesCompatibleConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SesCompatibleConfig()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .ses_compatible_config_access_key_id_last4 import SesCompatibleConfig_accessKeyIdLast4
        from .ses_compatible_config_from_name import SesCompatibleConfig_fromName
        from .ses_compatible_config_kind import SesCompatibleConfig_kind
        from .ses_configuration_set_name import SesConfigurationSetName

        from .ses_compatible_config_access_key_id_last4 import SesCompatibleConfig_accessKeyIdLast4
        from .ses_compatible_config_from_name import SesCompatibleConfig_fromName
        from .ses_compatible_config_kind import SesCompatibleConfig_kind
        from .ses_configuration_set_name import SesConfigurationSetName

        fields: dict[str, Callable[[Any], None]] = {
            "accessKeyIdLast4": lambda n : setattr(self, 'access_key_id_last4', n.get_object_value(SesCompatibleConfig_accessKeyIdLast4)),
            "configurationSet": lambda n : setattr(self, 'configuration_set', n.get_object_value(SesConfigurationSetName)),
            "configurationSetMissing": lambda n : setattr(self, 'configuration_set_missing', n.get_bool_value()),
            "endpoint": lambda n : setattr(self, 'endpoint', n.get_str_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "fromName": lambda n : setattr(self, 'from_name', n.get_object_value(SesCompatibleConfig_fromName)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SesCompatibleConfig_kind)),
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
        writer.write_str_value("endpoint", self.endpoint)
        writer.write_str_value("from", self.from_)
        writer.write_object_value("fromName", self.from_name)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("region", self.region)
        writer.write_additional_data_value(self.additional_data)
    

