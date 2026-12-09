from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .moment_test import MomentTest
    from .number_test import NumberTest
    from .presence_test import PresenceTest
    from .text_test import TextTest
    from .within_last_test import WithinLastTest

@dataclass
class CustomFieldTest(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes MomentTest, NumberTest, PresenceTest, TextTest, WithinLastTest
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type MomentTest
    moment_test: Optional[MomentTest] = None
    # Composed type representation for type NumberTest
    number_test: Optional[NumberTest] = None
    # Composed type representation for type PresenceTest
    presence_test: Optional[PresenceTest] = None
    # Composed type representation for type TextTest
    text_test: Optional[TextTest] = None
    # Composed type representation for type WithinLastTest
    within_last_test: Optional[WithinLastTest] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CustomFieldTest:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CustomFieldTest
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("kind")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = CustomFieldTest()
        if mapping_value and mapping_value.casefold() == "moment".casefold():
            from .moment_test import MomentTest

            result.moment_test = MomentTest()
        elif mapping_value and mapping_value.casefold() == "number".casefold():
            from .number_test import NumberTest

            result.number_test = NumberTest()
        elif mapping_value and mapping_value.casefold() == "presence".casefold():
            from .presence_test import PresenceTest

            result.presence_test = PresenceTest()
        elif mapping_value and mapping_value.casefold() == "text".casefold():
            from .text_test import TextTest

            result.text_test = TextTest()
        elif mapping_value and mapping_value.casefold() == "withinLast".casefold():
            from .within_last_test import WithinLastTest

            result.within_last_test = WithinLastTest()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .moment_test import MomentTest
        from .number_test import NumberTest
        from .presence_test import PresenceTest
        from .text_test import TextTest
        from .within_last_test import WithinLastTest

        if self.moment_test:
            return self.moment_test.get_field_deserializers()
        if self.number_test:
            return self.number_test.get_field_deserializers()
        if self.presence_test:
            return self.presence_test.get_field_deserializers()
        if self.text_test:
            return self.text_test.get_field_deserializers()
        if self.within_last_test:
            return self.within_last_test.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.moment_test is not None:
            writer.write_object_value(None, self.moment_test)
        elif self.number_test is not None:
            writer.write_object_value(None, self.number_test)
        elif self.presence_test is not None:
            writer.write_object_value(None, self.presence_test)
        elif self.text_test is not None:
            writer.write_object_value(None, self.text_test)
        elif self.within_last_test is not None:
            writer.write_object_value(None, self.within_last_test)
    

