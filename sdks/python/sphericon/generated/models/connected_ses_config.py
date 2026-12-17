from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connected_ses_config_kind import ConnectedSesConfig_kind
    from .ses_configuration_set_name import SesConfigurationSetName

@dataclass
class ConnectedSesConfig(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The compatible property
    compatible: Optional[bool] = None
    # The configurationSet property
    configuration_set: Optional[SesConfigurationSetName] = None
    # The configurationSetMissing property
    configuration_set_missing: Optional[bool] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
    connection_id: Optional[str] = None
    # The from property
    from_: Optional[str] = None
    # The fromName property
    from_name: Optional[str] = None
    # The kind property
    kind: Optional[ConnectedSesConfig_kind] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectedSesConfig:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectedSesConfig
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectedSesConfig()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connected_ses_config_kind import ConnectedSesConfig_kind
        from .ses_configuration_set_name import SesConfigurationSetName

        from .connected_ses_config_kind import ConnectedSesConfig_kind
        from .ses_configuration_set_name import SesConfigurationSetName

        fields: dict[str, Callable[[Any], None]] = {
            "compatible": lambda n : setattr(self, 'compatible', n.get_bool_value()),
            "configurationSet": lambda n : setattr(self, 'configuration_set', n.get_object_value(SesConfigurationSetName)),
            "configurationSetMissing": lambda n : setattr(self, 'configuration_set_missing', n.get_bool_value()),
            "connectionId": lambda n : setattr(self, 'connection_id', n.get_str_value()),
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "fromName": lambda n : setattr(self, 'from_name', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(ConnectedSesConfig_kind)),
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
        writer.write_bool_value("compatible", self.compatible)
        writer.write_object_value("configurationSet", self.configuration_set)
        writer.write_bool_value("configurationSetMissing", self.configuration_set_missing)
        writer.write_str_value("connectionId", self.connection_id)
        writer.write_str_value("from", self.from_)
        writer.write_str_value("fromName", self.from_name)
        writer.write_enum_value("kind", self.kind)
        writer.write_additional_data_value(self.additional_data)
    

