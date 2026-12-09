from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .frequency_cap import FrequencyCap
    from .sending_window import SendingWindow

@dataclass
class SendingRules(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Workspace's sending rules: its Frequency caps and its Sending windows. A new Workspace hasthree marketing texts per 1440 minutes on SMS and an SMS window of 8:00 to 20:00 every day. TheWorkspace answers for its compliance: the app keeps no table of laws, and the defaults are notlegal advice.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Frequency caps
    frequency_caps: Optional[list[FrequencyCap]] = None
    # The Sending windows
    sending_windows: Optional[list[SendingWindow]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingRules:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingRules
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SendingRules()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .frequency_cap import FrequencyCap
        from .sending_window import SendingWindow

        from .frequency_cap import FrequencyCap
        from .sending_window import SendingWindow

        fields: dict[str, Callable[[Any], None]] = {
            "frequencyCaps": lambda n : setattr(self, 'frequency_caps', n.get_collection_of_object_values(FrequencyCap)),
            "sendingWindows": lambda n : setattr(self, 'sending_windows', n.get_collection_of_object_values(SendingWindow)),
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
        writer.write_collection_of_object_values("frequencyCaps", self.frequency_caps)
        writer.write_collection_of_object_values("sendingWindows", self.sending_windows)
        writer.write_additional_data_value(self.additional_data)
    

