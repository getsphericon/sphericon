from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .moment_operator import MomentOperator
    from .moment_test_kind import MomentTest_kind

@dataclass
class MomentTest(AdditionalDataHolder, BackedModel, Parsable):
    """
    A test of a moment: before or after a calendar day. The day begins and ends in the workspace'stime zone, where a date without a time, or a date-time without a UTC offset, is read too; abirthday is a date, compared with the day as one. A missing value, or one that is neither a datenor a date-time, fails it.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The calendar day compared with
    day: Optional[datetime.date] = None
    # The kind property
    kind: Optional[MomentTest_kind] = None
    # Which side of `day` the moment is on
    operator: Optional[MomentOperator] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MomentTest:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MomentTest
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return MomentTest()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .moment_operator import MomentOperator
        from .moment_test_kind import MomentTest_kind

        from .moment_operator import MomentOperator
        from .moment_test_kind import MomentTest_kind

        fields: dict[str, Callable[[Any], None]] = {
            "day": lambda n : setattr(self, 'day', n.get_date_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(MomentTest_kind)),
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
        writer.write_date_value("day", self.day)
        writer.write_enum_value("kind", self.kind)
        writer.write_enum_value("operator", self.operator)
        writer.write_additional_data_value(self.additional_data)
    

