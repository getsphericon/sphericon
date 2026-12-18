from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .entity_id import EntityId
    from .sms_step_type import SmsStep_type

@dataclass
class SmsStep(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Step that sends an SMS through the Integration it names
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Step's id
    id: Optional[UUID] = None
    # The Integration the Step sends through, of the SMS Channel; null is the Channel's default
    integration_id: Optional[EntityId] = None
    # Whether the links of the text go out as short tracked links, whose clicks record `message.clicked` (ADR 0083)
    link_tracking: Optional[bool] = None
    # The text: plain text with Liquid merge tags (the Contact's fields, `event.action` and `event.properties`, `unsubscribe_url`), whose values are written as they are. It is sent to the Contact's phone with nothing appended.
    text: Optional[str] = None
    # The type property
    type: Optional[SmsStep_type] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SmsStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SmsStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SmsStep()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .entity_id import EntityId
        from .sms_step_type import SmsStep_type

        from .entity_id import EntityId
        from .sms_step_type import SmsStep_type

        fields: dict[str, Callable[[Any], None]] = {
            "id": lambda n : setattr(self, 'id', n.get_uuid_value()),
            "integrationId": lambda n : setattr(self, 'integration_id', n.get_object_value(EntityId)),
            "linkTracking": lambda n : setattr(self, 'link_tracking', n.get_bool_value()),
            "text": lambda n : setattr(self, 'text', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(SmsStep_type)),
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
        writer.write_additional_data_value(self.additional_data)
    

