from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .connection_account_balance import ConnectionAccountBalance
    from .connection_check_issue import ConnectionCheckIssue
    from .connection_check_state import ConnectionCheckState
    from .connection_feature_check import ConnectionFeatureCheck
    from .connection_permission_check import ConnectionPermissionCheck
    from .sender_warning import SenderWarning

@dataclass
class ConnectionCheck(AdditionalDataHolder, BackedModel, Parsable):
    """
    Account checks are independent of stored activation state.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Whether an account check found the account, a permission or a feature available.
    access: Optional[ConnectionCheckState] = None
    # The accountBalance property
    account_balance: Optional[ConnectionAccountBalance] = None
    # The features property
    features: Optional[list[ConnectionFeatureCheck]] = None
    # Absent when the check found nothing in the account's way.
    issue: Optional[ConnectionCheckIssue] = None
    # The permissions property
    permissions: Optional[list[ConnectionPermissionCheck]] = None
    # What the check found wrong with a setting, by code and property.
    warnings: Optional[list[SenderWarning]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ConnectionCheck:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ConnectionCheck
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ConnectionCheck()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .connection_account_balance import ConnectionAccountBalance
        from .connection_check_issue import ConnectionCheckIssue
        from .connection_check_state import ConnectionCheckState
        from .connection_feature_check import ConnectionFeatureCheck
        from .connection_permission_check import ConnectionPermissionCheck
        from .sender_warning import SenderWarning

        from .connection_account_balance import ConnectionAccountBalance
        from .connection_check_issue import ConnectionCheckIssue
        from .connection_check_state import ConnectionCheckState
        from .connection_feature_check import ConnectionFeatureCheck
        from .connection_permission_check import ConnectionPermissionCheck
        from .sender_warning import SenderWarning

        fields: dict[str, Callable[[Any], None]] = {
            "access": lambda n : setattr(self, 'access', n.get_enum_value(ConnectionCheckState)),
            "accountBalance": lambda n : setattr(self, 'account_balance', n.get_object_value(ConnectionAccountBalance)),
            "features": lambda n : setattr(self, 'features', n.get_collection_of_object_values(ConnectionFeatureCheck)),
            "issue": lambda n : setattr(self, 'issue', n.get_enum_value(ConnectionCheckIssue)),
            "permissions": lambda n : setattr(self, 'permissions', n.get_collection_of_object_values(ConnectionPermissionCheck)),
            "warnings": lambda n : setattr(self, 'warnings', n.get_collection_of_object_values(SenderWarning)),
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
        writer.write_enum_value("access", self.access)
        writer.write_object_value("accountBalance", self.account_balance)
        writer.write_collection_of_object_values("features", self.features)
        writer.write_enum_value("issue", self.issue)
        writer.write_collection_of_object_values("permissions", self.permissions)
        writer.write_collection_of_object_values("warnings", self.warnings)
        writer.write_additional_data_value(self.additional_data)
    

