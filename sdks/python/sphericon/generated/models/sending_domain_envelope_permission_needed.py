from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, ParseNodeHelper, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .sending_domain_envelope_permission_needed_member1 import SendingDomainEnvelope_permissionNeededMember1

@dataclass
class SendingDomainEnvelope_permissionNeeded(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes SendingDomainEnvelope_permissionNeededMember1, str
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type SendingDomainEnvelope_permissionNeededMember1
    sending_domain_envelope_permission_needed_member1: Optional[SendingDomainEnvelope_permissionNeededMember1] = None
    # Composed type representation for type str
    string: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SendingDomainEnvelope_permissionNeeded:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SendingDomainEnvelope_permissionNeeded
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        result = SendingDomainEnvelope_permissionNeeded()
        if string_value := parse_node.get_str_value():
            result.string = string_value
        else:
            from .sending_domain_envelope_permission_needed_member1 import SendingDomainEnvelope_permissionNeededMember1

            result.sending_domain_envelope_permission_needed_member1 = SendingDomainEnvelope_permissionNeededMember1()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .sending_domain_envelope_permission_needed_member1 import SendingDomainEnvelope_permissionNeededMember1

        if self.sending_domain_envelope_permission_needed_member1:
            return ParseNodeHelper.merge_deserializers_for_intersection_wrapper(self.sending_domain_envelope_permission_needed_member1)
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
            writer.write_object_value(None, self.sending_domain_envelope_permission_needed_member1)
    

