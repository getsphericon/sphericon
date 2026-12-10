from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .upsert_contact_input_birthday_member1 import UpsertContactInput_birthdayMember1

@dataclass
class UpsertContactInput_birthday(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes datetime.date, UpsertContactInput_birthdayMember1
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type datetime.date
    date_only: Optional[datetime.date] = None
    # Composed type representation for type UpsertContactInput_birthdayMember1
    upsert_contact_input_birthday_member1: Optional[UpsertContactInput_birthdayMember1] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> UpsertContactInput_birthday:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: UpsertContactInput_birthday
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = UpsertContactInput_birthday()
        if date_only_value := parse_node.get_date_value():
            result.date_only = date_only_value
        else:
            from .upsert_contact_input_birthday_member1 import UpsertContactInput_birthdayMember1

            result.upsert_contact_input_birthday_member1 = UpsertContactInput_birthdayMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .upsert_contact_input_birthday_member1 import UpsertContactInput_birthdayMember1

        if self.upsert_contact_input_birthday_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.upsert_contact_input_birthday_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.date_only:
            writer.write_date_value(None, self.date_only)
        else:
            writer.write_object_value(None, self.upsert_contact_input_birthday_member1)
    

