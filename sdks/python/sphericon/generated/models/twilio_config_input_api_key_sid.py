from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .twilio_config_input_api_key_sid_member1 import TwilioConfigInput_apiKeySidMember1

@dataclass
class TwilioConfigInput_apiKeySid(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes str, TwilioConfigInput_apiKeySidMember1
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type str
    string: Optional[str] = None
    # Composed type representation for type TwilioConfigInput_apiKeySidMember1
    twilio_config_input_api_key_sid_member1: Optional[TwilioConfigInput_apiKeySidMember1] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> TwilioConfigInput_apiKeySid:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: TwilioConfigInput_apiKeySid
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = TwilioConfigInput_apiKeySid()
        if string_value := parse_node.get_str_value():
            result.string = string_value
        else:
            from .twilio_config_input_api_key_sid_member1 import TwilioConfigInput_apiKeySidMember1

            result.twilio_config_input_api_key_sid_member1 = TwilioConfigInput_apiKeySidMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .twilio_config_input_api_key_sid_member1 import TwilioConfigInput_apiKeySidMember1

        if self.twilio_config_input_api_key_sid_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.twilio_config_input_api_key_sid_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.string:
            writer.write_str_value(None, self.string)
        else:
            writer.write_object_value(None, self.twilio_config_input_api_key_sid_member1)
    

