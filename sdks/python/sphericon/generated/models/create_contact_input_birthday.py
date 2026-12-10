from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .create_contact_input_birthday_member1 import CreateContactInput_birthdayMember1

@dataclass
class CreateContactInput_birthday(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes CreateContactInput_birthdayMember1, datetime.date
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type CreateContactInput_birthdayMember1
    create_contact_input_birthday_member1: Optional[CreateContactInput_birthdayMember1] = None
    # Composed type representation for type datetime.date
    date_only: Optional[datetime.date] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> CreateContactInput_birthday:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: CreateContactInput_birthday
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = CreateContactInput_birthday()
        if date_only_value := parse_node.get_date_value():
            result.date_only = date_only_value
        else:
            from .create_contact_input_birthday_member1 import CreateContactInput_birthdayMember1

            result.create_contact_input_birthday_member1 = CreateContactInput_birthdayMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .create_contact_input_birthday_member1 import CreateContactInput_birthdayMember1

        if self.create_contact_input_birthday_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.create_contact_input_birthday_member1)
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
            writer.write_object_value(None, self.create_contact_input_birthday_member1)
    

