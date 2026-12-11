from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .ses_configuration_set_name import SesConfigurationSetName
    from .ses_config_input_endpoint import SesConfigInput_endpoint
    from .ses_config_input_from_name import SesConfigInput_fromName
    from .ses_config_input_kind import SesConfigInput_kind

@dataclass
class SesConfigInput(BackedModel, Parsable):
    """
    SES credentials as an update writes them: a blank secret keeps the stored one
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The access key ID; an update takes blank as keeping the stored one, a create requires it
    access_key_id: Optional[str] = None
    # The SES configuration set every send through the Integration names, to route it to a dedicated IP pool. Omit or null to send through the account's default pool; an update that omits it clears it. Saving asks SES whether the set exists, best effort: an unknown set saves with `configurationSetMissing` and is never refused
    configuration_set: Optional[SesConfigurationSetName] = None
    # Custom SES-compatible API endpoint (e.g. a self-hosted gateway); empty for AWS
    endpoint: Optional[SesConfigInput_endpoint] = None
    # The from property
    from_: Optional[str] = None
    # The fromName property
    from_name: Optional[SesConfigInput_fromName] = None
    # The kind property
    kind: Optional[SesConfigInput_kind] = None
    # The region it sends from
    region: Optional[str] = None
    # The secret access key; an update takes blank as keeping the stored one, a create requires it
    secret_access_key: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SesConfigInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SesConfigInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SesConfigInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .ses_configuration_set_name import SesConfigurationSetName
        from .ses_config_input_endpoint import SesConfigInput_endpoint
        from .ses_config_input_from_name import SesConfigInput_fromName
        from .ses_config_input_kind import SesConfigInput_kind

        from .ses_configuration_set_name import SesConfigurationSetName
        from .ses_config_input_endpoint import SesConfigInput_endpoint
        from .ses_config_input_from_name import SesConfigInput_fromName
        from .ses_config_input_kind import SesConfigInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "accessKeyId": lambda n : setattr(self, 'access_key_id', n.get_str_value()),
            "configurationSet": lambda n : setattr(self, 'configuration_set', n.get_object_value(SesConfigurationSetName)),
            "endpoint": lambda n : setattr(self, 'endpoint', n.get_object_value(SesConfigInput_endpoint)),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "fromName": lambda n : setattr(self, 'from_name', n.get_object_value(SesConfigInput_fromName)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SesConfigInput_kind)),
            "region": lambda n : setattr(self, 'region', n.get_str_value()),
            "secretAccessKey": lambda n : setattr(self, 'secret_access_key', n.get_str_value()),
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
        writer.write_str_value("accessKeyId", self.access_key_id)
        writer.write_object_value("configurationSet", self.configuration_set)
        writer.write_object_value("endpoint", self.endpoint)
        writer.write_str_value("from", self.from_)
        writer.write_object_value("fromName", self.from_name)
        writer.write_enum_value("kind", self.kind)
        writer.write_str_value("region", self.region)
        writer.write_str_value("secretAccessKey", self.secret_access_key)
    

