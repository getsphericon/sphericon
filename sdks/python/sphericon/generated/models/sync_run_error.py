from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .sync_run_action import SyncRunAction
    from .sync_run_error_code import SyncRunErrorCode

@dataclass
class SyncRunError(AdditionalDataHolder, BackedModel, Parsable):
    """
    A safe reason of a failed read: it carries no text of the Provider.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # What to do about a failure: try again, authorize the Connection again, or wait.
    action: Optional[SyncRunAction] = None
    # Why a read of a Sync run failed, from the app's own closed set.
    code: Optional[SyncRunErrorCode] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SyncRunError:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SyncRunError
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SyncRunError()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .sync_run_action import SyncRunAction
        from .sync_run_error_code import SyncRunErrorCode

        from .sync_run_action import SyncRunAction
        from .sync_run_error_code import SyncRunErrorCode

        fields: dict[str, Callable[[Any], None]] = {
            "action": lambda n : setattr(self, 'action', n.get_enum_value(SyncRunAction)),
            "code": lambda n : setattr(self, 'code', n.get_enum_value(SyncRunErrorCode)),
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
        writer.write_enum_value("action", self.action)
        writer.write_enum_value("code", self.code)
        writer.write_additional_data_value(self.additional_data)
    

