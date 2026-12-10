from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .mail_from_record_found_member1 import MailFromRecord_foundMember1

@dataclass
class MailFromRecord_found(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes bool, MailFromRecord_foundMember1
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type bool
    boolean: Optional[bool] = None
    # Composed type representation for type MailFromRecord_foundMember1
    mail_from_record_found_member1: Optional[MailFromRecord_foundMember1] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> MailFromRecord_found:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: MailFromRecord_found
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = MailFromRecord_found()
        if boolean_value := parse_node.get_bool_value():
            result.boolean = boolean_value
        else:
            from .mail_from_record_found_member1 import MailFromRecord_foundMember1

            result.mail_from_record_found_member1 = MailFromRecord_foundMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .mail_from_record_found_member1 import MailFromRecord_foundMember1

        if self.mail_from_record_found_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.mail_from_record_found_member1)
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.boolean:
            writer.write_bool_value(None, self.boolean)
        else:
            writer.write_object_value(None, self.mail_from_record_found_member1)
    

