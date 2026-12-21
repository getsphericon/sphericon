from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .provider_limit_source import ProviderLimitSource
    from .provider_limit_value_limit import ProviderLimitValue_limit

@dataclass
class ProviderLimitValue(AdditionalDataHolder, BackedModel, Parsable):
    """
    One effective ceiling: the lowest of the set and the reported value, the set one on a tie
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The ceiling in messages; null means this window is not limited
    limit: Optional[ProviderLimitValue_limit] = None
    # Where the ceiling comes from; null when there is none
    source: Optional[ProviderLimitSource] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ProviderLimitValue:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ProviderLimitValue
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ProviderLimitValue()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .provider_limit_source import ProviderLimitSource
        from .provider_limit_value_limit import ProviderLimitValue_limit

        from .provider_limit_source import ProviderLimitSource
        from .provider_limit_value_limit import ProviderLimitValue_limit

        fields: dict[str, Callable[[Any], None]] = {
            "limit": lambda n : setattr(self, 'limit', n.get_object_value(ProviderLimitValue_limit)),
            "source": lambda n : setattr(self, 'source', n.get_enum_value(ProviderLimitSource)),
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
        writer.write_object_value("limit", self.limit)
        writer.write_enum_value("source", self.source)
        writer.write_additional_data_value(self.additional_data)
    

