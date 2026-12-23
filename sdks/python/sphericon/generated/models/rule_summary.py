from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .rule_activity_state import RuleActivityState
    from .timestamp import Timestamp

@dataclass
class RuleSummary(AdditionalDataHolder, BackedModel, Parsable):
    """
    A Rule in the list; its get answers the definitions
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # When the Rule last became active by Publish. It acts only on Events recorded after it.
    activated_at: Optional[Timestamp] = None
    # Whether it acts: active reacts to Events, inactive acts on nothing
    activity_state: Optional[RuleActivityState] = None
    # Creation timestamp
    created_at: Optional[datetime.datetime] = None
    # When the Rule was deleted (discarded): it is kept with its Firings, read by id only, never fires and changes no more. Null while it is kept.
    discarded_at: Optional[Timestamp] = None
    # Whether it has unpublished changes
    has_draft: Optional[bool] = None
    # Whether it has a published version
    has_live: Optional[bool] = None
    # Unique identifier
    id: Optional[str] = None
    # Rule name
    name: Optional[str] = None
    # The revision of the state this answer shows (ADR 0119): an update, Publish and Revert name it in `If-Match`; it is the answer's `ETag`
    revision: Optional[int] = None
    # Last update timestamp
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleSummary:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleSummary
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleSummary()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .rule_activity_state import RuleActivityState
        from .timestamp import Timestamp

        from .rule_activity_state import RuleActivityState
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "activatedAt": lambda n : setattr(self, 'activated_at', n.get_object_value(Timestamp)),
            "activityState": lambda n : setattr(self, 'activity_state', n.get_enum_value(RuleActivityState)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "discardedAt": lambda n : setattr(self, 'discarded_at', n.get_object_value(Timestamp)),
            "hasDraft": lambda n : setattr(self, 'has_draft', n.get_bool_value()),
            "hasLive": lambda n : setattr(self, 'has_live', n.get_bool_value()),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_object_value("activatedAt", self.activated_at)
        writer.write_enum_value("activityState", self.activity_state)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("discardedAt", self.discarded_at)
        writer.write_bool_value("hasDraft", self.has_draft)
        writer.write_bool_value("hasLive", self.has_live)
        writer.write_str_value("id", self.id)
        writer.write_str_value("name", self.name)
        writer.write_int_value("revision", self.revision)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

