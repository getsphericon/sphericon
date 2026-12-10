from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .country_code import CountryCode
    from .frequency_cap_channel import FrequencyCapChannel
    from .frequency_cap_max_messages import FrequencyCapMaxMessages
    from .frequency_cap_period_minutes import FrequencyCapPeriodMinutes

@dataclass
class FrequencyCap(AdditionalDataHolder, BackedModel, Parsable):
    """
    One of the Workspace's Frequency caps (ADR 0137): at most `maxMessages` marketing messages to oneDestination on the Channel per rolling `periodMinutes`. A cap with a country is for the numbers ofthat country and outranks the Channel's own; one with no maximum removes the cap there. EveryBroadcast and Automation message counts; Transactional messages and Test sends do not.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Channel it counts on
    channel: Optional[FrequencyCapChannel] = None
    # The country of the numbers it is for, on a phone Channel only; null for every Destination onthe Channel
    country: Optional[CountryCode] = None
    # The most marketing messages one Destination receives in the period; null removes the cap
    max_messages: Optional[FrequencyCapMaxMessages] = None
    # The rolling period in minutes; null exactly when the maximum is
    period_minutes: Optional[FrequencyCapPeriodMinutes] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> FrequencyCap:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: FrequencyCap
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return FrequencyCap()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .country_code import CountryCode
        from .frequency_cap_channel import FrequencyCapChannel
        from .frequency_cap_max_messages import FrequencyCapMaxMessages
        from .frequency_cap_period_minutes import FrequencyCapPeriodMinutes

        from .country_code import CountryCode
        from .frequency_cap_channel import FrequencyCapChannel
        from .frequency_cap_max_messages import FrequencyCapMaxMessages
        from .frequency_cap_period_minutes import FrequencyCapPeriodMinutes

        fields: dict[str, Callable[[Any], None]] = {
            "channel": lambda n : setattr(self, 'channel', n.get_enum_value(FrequencyCapChannel)),
            "country": lambda n : setattr(self, 'country', n.get_object_value(CountryCode)),
            "maxMessages": lambda n : setattr(self, 'max_messages', n.get_object_value(FrequencyCapMaxMessages)),
            "periodMinutes": lambda n : setattr(self, 'period_minutes', n.get_object_value(FrequencyCapPeriodMinutes)),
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
        writer.write_enum_value("channel", self.channel)
        writer.write_object_value("country", self.country)
        writer.write_object_value("maxMessages", self.max_messages)
        writer.write_object_value("periodMinutes", self.period_minutes)
        writer.write_additional_data_value(self.additional_data)
    

