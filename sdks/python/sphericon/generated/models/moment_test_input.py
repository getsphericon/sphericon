from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .moment_operator import MomentOperator
    from .moment_test_input_kind import MomentTestInput_kind

@dataclass
class MomentTestInput(BackedModel, Parsable):
    """
    A test of a moment: before or after `at`. Only a date-time with a UTC offset is a moment: amissing value, a date without a time, a date-time without an offset or a value that is not adate-time fails it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The moment compared with
    at: Optional[datetime.datetime] = None
    # The kind property
    kind: Optional[MomentTestInput_kind] = None
    # Which side of `at` the moment is on
    operator: Optional[MomentOperator] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MomentTestInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MomentTestInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MomentTestInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .moment_operator import MomentOperator
        from .moment_test_input_kind import MomentTestInput_kind

        from .moment_operator import MomentOperator
        from .moment_test_input_kind import MomentTestInput_kind

        fields: dict[str, Callable[[Any], None]] = {
            "at": lambda n : setattr(self, 'at', n.get_datetime_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(MomentTestInput_kind)),
            "operator": lambda n : setattr(self, 'operator', n.get_enum_value(MomentOperator)),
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
        writer.write_datetime_value("at", self.at)
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("operator", self.operator)
    

