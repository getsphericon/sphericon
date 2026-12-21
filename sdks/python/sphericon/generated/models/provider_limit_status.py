from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .provider_limit_value import ProviderLimitValue
    from .provider_limit_warning import ProviderLimitWarning

@dataclass
class ProviderLimitStatus(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Provider limit as enforced
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Most messages per rolling 24 hours
    per_day: Optional[ProviderLimitValue] = None
    # Most messages per second
    per_second: Optional[ProviderLimitValue] = None
    # Messages sent through the Connection over the last 24 hours, by every Integration through it: what the provider's own quota counts
    sent_last24h: Optional[int] = None
    # Reasons to review the limit; empty when there is nothing to flag
    warnings: Optional[list[ProviderLimitWarning]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ProviderLimitStatus:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ProviderLimitStatus
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ProviderLimitStatus()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .provider_limit_value import ProviderLimitValue
        from .provider_limit_warning import ProviderLimitWarning

        from .provider_limit_value import ProviderLimitValue
        from .provider_limit_warning import ProviderLimitWarning

        fields: dict[str, Callable[[Any], None]] = {
            "perDay": lambda n : setattr(self, 'per_day', n.get_object_value(ProviderLimitValue)),
            "perSecond": lambda n : setattr(self, 'per_second', n.get_object_value(ProviderLimitValue)),
            "sentLast24h": lambda n : setattr(self, 'sent_last24h', n.get_int_value()),
            "warnings": lambda n : setattr(self, 'warnings', n.get_collection_of_enum_values(ProviderLimitWarning)),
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
        writer.write_object_value("perDay", self.per_day)
        writer.write_object_value("perSecond", self.per_second)
        writer.write_int_value("sentLast24h", self.sent_last24h)
        writer.write_collection_of_enum_values("warnings", self.warnings)
        writer.write_additional_data_value(self.additional_data)
    

