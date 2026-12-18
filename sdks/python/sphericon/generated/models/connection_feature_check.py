from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_check_issue import ConnectionCheckIssue
    from .connection_check_state import ConnectionCheckState
    from .connection_hook_state import ConnectionHookState
    from .provider_capability import ProviderCapability

@dataclass
class ConnectionFeatureCheck(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Whether an account check found the account, a permission or a feature available.
    availability: Optional[ConnectionCheckState] = None
    # A capability an installed adapter offers.
    capability: Optional[ProviderCapability] = None
    # Present for delivery callbacks only.
    hook_state: Optional[ConnectionHookState] = None
    # Absent when the check found nothing in the feature's way.
    issue: Optional[ConnectionCheckIssue] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionFeatureCheck:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionFeatureCheck
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectionFeatureCheck()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_check_issue import ConnectionCheckIssue
        from .connection_check_state import ConnectionCheckState
        from .connection_hook_state import ConnectionHookState
        from .provider_capability import ProviderCapability

        from .connection_check_issue import ConnectionCheckIssue
        from .connection_check_state import ConnectionCheckState
        from .connection_hook_state import ConnectionHookState
        from .provider_capability import ProviderCapability

        fields: dict[str, Callable[[Any], None]] = {
            "availability": lambda n : setattr(self, 'availability', n.get_enum_value(ConnectionCheckState)),
            "capability": lambda n : setattr(self, 'capability', n.get_enum_value(ProviderCapability)),
            "hookState": lambda n : setattr(self, 'hook_state', n.get_enum_value(ConnectionHookState)),
            "issue": lambda n : setattr(self, 'issue', n.get_enum_value(ConnectionCheckIssue)),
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
        writer.write_enum_value("availability", self.availability)
        writer.write_enum_value("capability", self.capability)
        writer.write_enum_value("hookState", self.hook_state)
        writer.write_enum_value("issue", self.issue)
        writer.write_additional_data_value(self.additional_data)
    

