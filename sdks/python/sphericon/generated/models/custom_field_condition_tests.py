from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .moment_operator import MomentOperator
    from .number_operator import NumberOperator
    from .presence_operator import PresenceOperator
    from .text_operator import TextOperator

@dataclass
class CustomFieldConditionTests(AdditionalDataHolder, BackedModel, Parsable):
    """
    The tests a Condition's Custom field test takes on a field of one type, each with theoperators it takes there; an empty list is a test the type does not take
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The operators of a moment test
    moment: Optional[list[MomentOperator]] = None
    # The operators of a number test
    number: Optional[list[NumberOperator]] = None
    # The operators of a presence test
    presence: Optional[list[PresenceOperator]] = None
    # The operators of a text test
    text: Optional[list[TextOperator]] = None
    # Whether it takes the test of the last days
    within_last: Optional[bool] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CustomFieldConditionTests:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CustomFieldConditionTests
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return CustomFieldConditionTests()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .moment_operator import MomentOperator
        from .number_operator import NumberOperator
        from .presence_operator import PresenceOperator
        from .text_operator import TextOperator

        from .moment_operator import MomentOperator
        from .number_operator import NumberOperator
        from .presence_operator import PresenceOperator
        from .text_operator import TextOperator

        fields: dict[str, Callable[[Any], None]] = {
            "moment": lambda n : setattr(self, 'moment', n.get_collection_of_enum_values(MomentOperator)),
            "number": lambda n : setattr(self, 'number', n.get_collection_of_enum_values(NumberOperator)),
            "presence": lambda n : setattr(self, 'presence', n.get_collection_of_enum_values(PresenceOperator)),
            "text": lambda n : setattr(self, 'text', n.get_collection_of_enum_values(TextOperator)),
            "withinLast": lambda n : setattr(self, 'within_last', n.get_bool_value()),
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
        writer.write_collection_of_enum_values("moment", self.moment)
        writer.write_collection_of_enum_values("number", self.number)
        writer.write_collection_of_enum_values("presence", self.presence)
        writer.write_collection_of_enum_values("text", self.text)
        writer.write_bool_value("withinLast", self.within_last)
        writer.write_additional_data_value(self.additional_data)
    

