from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .sms_step_input_type import SmsStepInput_type

@dataclass
class SmsStepInput(BackedModel, Parsable):
    """
    A Step that sends an SMS, as a request writes it
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The Step's id; omitted, the Step is given one
    id: Optional[UUID] = None
    # The Integration the Step sends through, of the SMS Channel; null or omitted is the Channel's default
    integration_id: Optional[EntityId] = None
    # Whether the links of the text go out as short tracked links (ADR 0083). On when omitted.
    link_tracking: Optional[bool] = None
    # The text, as on a stored SMS Step: each http(s) link a short tracked link on the Tracking domain unless `linkTracking` is false; the save refuses a text over the part limit, its links counted as short links.
    text: Optional[str] = None
    # The type property
    type: Optional[SmsStepInput_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SmsStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SmsStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SmsStepInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .sms_step_input_type import SmsStepInput_type

        from .entity_id import EntityId
        from .sms_step_input_type import SmsStepInput_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "linkTracking": lambda n : setattr(self, 'link_tracking', n.get_bool_value()),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(SmsStepInput_type)),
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
        writer.write_uuid_value("id", self.id)
        writer.write_object_value("integrationId", self.integration_id)
        writer.write_bool_value("linkTracking", self.link_tracking)
        writer.write_str_value("text", self.text)
        writer.write_enum_value("type", self.type)
    

