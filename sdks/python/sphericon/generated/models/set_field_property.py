from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_property_source import RulePropertySource
    from .set_field_property_kind import SetFieldProperty_kind

@dataclass
class SetFieldProperty(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Set field that copies one property of an Event: whose it is in `subject`, its key in a fieldof its own, so a key holding a dot is one key. A Rule admits only the Event it fired on. Wherethe Event lacks the property, the Action is skipped with `no_property`; where the Customfield's type does not read the value, with `type_mismatch`; where the field is gone from thecatalogue, with `no_field`.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The property's key
    key: Optional[str] = None
    # The kind property
    kind: Optional[SetFieldProperty_kind] = None
    # Whose property it is
    subject: Optional[RulePropertySource] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SetFieldProperty:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SetFieldProperty
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SetFieldProperty()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_property_source import RulePropertySource
        from .set_field_property_kind import SetFieldProperty_kind

        from .rule_property_source import RulePropertySource
        from .set_field_property_kind import SetFieldProperty_kind

        fields: dict[str, Callable[[Any], None]] = {
            "key": lambda n : setattr(self, 'key', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SetFieldProperty_kind)),
            "subject": lambda n : setattr(self, 'subject', n.get_object_value(RulePropertySource)),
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
        writer.write_str_value("key", self.key)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("subject", self.subject)
        writer.write_additional_data_value(self.additional_data)
    

