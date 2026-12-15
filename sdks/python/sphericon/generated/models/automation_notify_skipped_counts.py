from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

@dataclass
class AutomationNotifySkippedCounts(AdditionalDataHolder, BackedModel, Parsable):
    """
    How many times a Notify step was skipped, by reason
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Every Member the Step names had left the Workspace
    no_members: Optional[int] = None
    # The Instance has no outbound mail, so no System sender
    no_system_sender: Optional[int] = None
    # The Workspace's hourly cap of Notices was reached
    notify_cap: Optional[int] = None
    # The text could not be rendered with the Contact's data
    render_failed: Optional[int] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationNotifySkippedCounts:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationNotifySkippedCounts
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationNotifySkippedCounts()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        fields: dict[str, Callable[[Any], None]] = {
            "noMembers": lambda n : setattr(self, 'no_members', n.get_int_value()),
            "noSystemSender": lambda n : setattr(self, 'no_system_sender', n.get_int_value()),
            "notifyCap": lambda n : setattr(self, 'notify_cap', n.get_int_value()),
            "renderFailed": lambda n : setattr(self, 'render_failed', n.get_int_value()),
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
        writer.write_int_value("noMembers", self.no_members)
        writer.write_int_value("noSystemSender", self.no_system_sender)
        writer.write_int_value("notifyCap", self.notify_cap)
        writer.write_int_value("renderFailed", self.render_failed)
        writer.write_additional_data_value(self.additional_data)
    

