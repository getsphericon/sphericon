from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .integration_config_input import IntegrationConfigInput
    from .json_object import JsonObject
    from .max_per_day import MaxPerDay
    from .max_per_second import MaxPerSecond
    from .update_integration_input_preset import UpdateIntegrationInput_preset

@dataclass
class UpdateIntegrationInput(BackedModel, Parsable):
    """
    Update an Integration. Omit `config` to keep stored credentials; blank secret fields inside it keep the stored secret.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Provider config submitted by the caller, discriminated by `kind`.
    config: Optional[IntegrationConfigInput] = None
    # The enabled property
    enabled: Optional[bool] = None
    # The isDefault property
    is_default: Optional[bool] = None
    # Provider limit: most messages per rolling 24 hours (1 to 100 000 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
    max_per_day: Optional[MaxPerDay] = None
    # Provider limit: most messages per second (1 to 10 000); null clears the limit, omit to keep. An SES-compatible service (`sesCompatible`) cannot be left without it
    max_per_second: Optional[MaxPerSecond] = None
    # What a person calls a named row (a Tag, a Segment, a Rule, an Automation, a Template, aBroadcast, an Integration, a token, a Passkey, a Workspace): at most 100 characters. Surroundingspaces are trimmed before the name is stored, and a name that is empty then is refused (400).
    name: Optional[str] = None
    # The Preset's params. A secret that is blank, omitted or `********` stays as saved; a new value rotates it (the old one stays valid until retired): a Twilio integration's `auth_token` rotates this way, leaving its send credentials as they are. A Telegram integration takes none
    params: Optional[JsonObject] = None
    # Name of a Preset from `presets_list`; null removes it. Changing it requires `params` in full: no secret carries over. A Telegram or Twilio integration's Preset is fixed, and no other integration takes the `telegram` or the `twilio` Preset
    preset: Optional[UpdateIntegrationInput_preset] = None
    # Stop accepting the retiring value of every rotating secret
    retire_secrets: Optional[bool] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpdateIntegrationInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpdateIntegrationInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return UpdateIntegrationInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .integration_config_input import IntegrationConfigInput
        from .json_object import JsonObject
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond
        from .update_integration_input_preset import UpdateIntegrationInput_preset

        from .integration_config_input import IntegrationConfigInput
        from .json_object import JsonObject
        from .max_per_day import MaxPerDay
        from .max_per_second import MaxPerSecond
        from .update_integration_input_preset import UpdateIntegrationInput_preset

        fields: dict[str, Callable[[Any], None]] = {
            "config": lambda n : setattr(self, 'config', n.get_object_value(IntegrationConfigInput)),
            "enabled": lambda n : setattr(self, 'enabled', n.get_bool_value()),
            "isDefault": lambda n : setattr(self, 'is_default', n.get_bool_value()),
            "maxPerDay": lambda n : setattr(self, 'max_per_day', n.get_object_value(MaxPerDay)),
            "maxPerSecond": lambda n : setattr(self, 'max_per_second', n.get_object_value(MaxPerSecond)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "params": lambda n : setattr(self, 'params', n.get_object_value(JsonObject)),
            "preset": lambda n : setattr(self, 'preset', n.get_object_value(UpdateIntegrationInput_preset)),
            "retireSecrets": lambda n : setattr(self, 'retire_secrets', n.get_bool_value()),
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
        writer.write_object_value("config", self.config)
        writer.write_bool_value("enabled", self.enabled)
        writer.write_bool_value("isDefault", self.is_default)
        writer.write_object_value("maxPerDay", self.max_per_day)
        writer.write_object_value("maxPerSecond", self.max_per_second)
        writer.write_str_value("name", self.name)
        writer.write_object_value("params", self.params)
        writer.write_object_value("preset", self.preset)
        writer.write_bool_value("retireSecrets", self.retire_secrets)
    

