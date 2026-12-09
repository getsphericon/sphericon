from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .postal_address import PostalAddress

from .postal_address import PostalAddress

@dataclass
class WorkspaceResource_postalAddress(PostalAddress, Parsable):
    """
    The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console's Workspace settings.
    """
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WorkspaceResource_postalAddress:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WorkspaceResource_postalAddress
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WorkspaceResource_postalAddress()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .postal_address import PostalAddress

        from .postal_address import PostalAddress

        fields: dict[str, Callable[[Any], None]] = {
        }
        super_fields = super().get_field_deserializers()
        fields.update(super_fields)
        return fields
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        super().serialize(writer)
    

