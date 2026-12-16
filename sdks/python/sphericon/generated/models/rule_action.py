from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .apply_tag_action import ApplyTagAction
    from .enroll_action import EnrollAction
    from .http_action import HttpAction
    from .notify_action import NotifyAction
    from .record_opt_out_action import RecordOptOutAction
    from .remove_tag_action import RemoveTagAction
    from .set_field_action import SetFieldAction

@dataclass
class RuleAction(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ApplyTagAction, EnrollAction, HttpAction, NotifyAction, RecordOptOutAction, RemoveTagAction, SetFieldAction
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ApplyTagAction
    apply_tag_action: Optional[ApplyTagAction] = None
    # Composed type representation for type EnrollAction
    enroll_action: Optional[EnrollAction] = None
    # Composed type representation for type HttpAction
    http_action: Optional[HttpAction] = None
    # Composed type representation for type NotifyAction
    notify_action: Optional[NotifyAction] = None
    # Composed type representation for type RecordOptOutAction
    record_opt_out_action: Optional[RecordOptOutAction] = None
    # Composed type representation for type RemoveTagAction
    remove_tag_action: Optional[RemoveTagAction] = None
    # Composed type representation for type SetFieldAction
    set_field_action: Optional[SetFieldAction] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleAction:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleAction
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("type")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = RuleAction()
        if mapping_value and mapping_value.casefold() == "apply_tag".casefold():
            from .apply_tag_action import ApplyTagAction

            result.apply_tag_action = ApplyTagAction()
        elif mapping_value and mapping_value.casefold() == "enroll".casefold():
            from .enroll_action import EnrollAction

            result.enroll_action = EnrollAction()
        elif mapping_value and mapping_value.casefold() == "http".casefold():
            from .http_action import HttpAction

            result.http_action = HttpAction()
        elif mapping_value and mapping_value.casefold() == "notify".casefold():
            from .notify_action import NotifyAction

            result.notify_action = NotifyAction()
        elif mapping_value and mapping_value.casefold() == "record_opt_out".casefold():
            from .record_opt_out_action import RecordOptOutAction

            result.record_opt_out_action = RecordOptOutAction()
        elif mapping_value and mapping_value.casefold() == "remove_tag".casefold():
            from .remove_tag_action import RemoveTagAction

            result.remove_tag_action = RemoveTagAction()
        elif mapping_value and mapping_value.casefold() == "set_field".casefold():
            from .set_field_action import SetFieldAction

            result.set_field_action = SetFieldAction()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .apply_tag_action import ApplyTagAction
        from .enroll_action import EnrollAction
        from .http_action import HttpAction
        from .notify_action import NotifyAction
        from .record_opt_out_action import RecordOptOutAction
        from .remove_tag_action import RemoveTagAction
        from .set_field_action import SetFieldAction

        if self.apply_tag_action:
            return self.apply_tag_action.get_field_deserializers()
        if self.enroll_action:
            return self.enroll_action.get_field_deserializers()
        if self.http_action:
            return self.http_action.get_field_deserializers()
        if self.notify_action:
            return self.notify_action.get_field_deserializers()
        if self.record_opt_out_action:
            return self.record_opt_out_action.get_field_deserializers()
        if self.remove_tag_action:
            return self.remove_tag_action.get_field_deserializers()
        if self.set_field_action:
            return self.set_field_action.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.apply_tag_action is not None:
            writer.write_object_value(None, self.apply_tag_action)
        elif self.enroll_action is not None:
            writer.write_object_value(None, self.enroll_action)
        elif self.http_action is not None:
            writer.write_object_value(None, self.http_action)
        elif self.notify_action is not None:
            writer.write_object_value(None, self.notify_action)
        elif self.record_opt_out_action is not None:
            writer.write_object_value(None, self.record_opt_out_action)
        elif self.remove_tag_action is not None:
            writer.write_object_value(None, self.remove_tag_action)
        elif self.set_field_action is not None:
            writer.write_object_value(None, self.set_field_action)
    

