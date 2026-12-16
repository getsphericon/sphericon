from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .apply_tag_action_input import ApplyTagActionInput
    from .enroll_action_input import EnrollActionInput
    from .http_action_input import HttpActionInput
    from .notify_action_input import NotifyActionInput
    from .record_opt_out_action_input import RecordOptOutActionInput
    from .remove_tag_action_input import RemoveTagActionInput
    from .set_field_action_input import SetFieldActionInput

@dataclass
class RuleActionInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ApplyTagActionInput, EnrollActionInput, HttpActionInput, NotifyActionInput, RecordOptOutActionInput, RemoveTagActionInput, SetFieldActionInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ApplyTagActionInput
    apply_tag_action_input: Optional[ApplyTagActionInput] = None
    # Composed type representation for type EnrollActionInput
    enroll_action_input: Optional[EnrollActionInput] = None
    # Composed type representation for type HttpActionInput
    http_action_input: Optional[HttpActionInput] = None
    # Composed type representation for type NotifyActionInput
    notify_action_input: Optional[NotifyActionInput] = None
    # Composed type representation for type RecordOptOutActionInput
    record_opt_out_action_input: Optional[RecordOptOutActionInput] = None
    # Composed type representation for type RemoveTagActionInput
    remove_tag_action_input: Optional[RemoveTagActionInput] = None
    # Composed type representation for type SetFieldActionInput
    set_field_action_input: Optional[SetFieldActionInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleActionInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleActionInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("type")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = RuleActionInput()
        if mapping_value and mapping_value.casefold() == "apply_tag".casefold():
            from .apply_tag_action_input import ApplyTagActionInput

            result.apply_tag_action_input = ApplyTagActionInput()
        elif mapping_value and mapping_value.casefold() == "enroll".casefold():
            from .enroll_action_input import EnrollActionInput

            result.enroll_action_input = EnrollActionInput()
        elif mapping_value and mapping_value.casefold() == "http".casefold():
            from .http_action_input import HttpActionInput

            result.http_action_input = HttpActionInput()
        elif mapping_value and mapping_value.casefold() == "notify".casefold():
            from .notify_action_input import NotifyActionInput

            result.notify_action_input = NotifyActionInput()
        elif mapping_value and mapping_value.casefold() == "record_opt_out".casefold():
            from .record_opt_out_action_input import RecordOptOutActionInput

            result.record_opt_out_action_input = RecordOptOutActionInput()
        elif mapping_value and mapping_value.casefold() == "remove_tag".casefold():
            from .remove_tag_action_input import RemoveTagActionInput

            result.remove_tag_action_input = RemoveTagActionInput()
        elif mapping_value and mapping_value.casefold() == "set_field".casefold():
            from .set_field_action_input import SetFieldActionInput

            result.set_field_action_input = SetFieldActionInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .apply_tag_action_input import ApplyTagActionInput
        from .enroll_action_input import EnrollActionInput
        from .http_action_input import HttpActionInput
        from .notify_action_input import NotifyActionInput
        from .record_opt_out_action_input import RecordOptOutActionInput
        from .remove_tag_action_input import RemoveTagActionInput
        from .set_field_action_input import SetFieldActionInput

        if self.apply_tag_action_input:
            return self.apply_tag_action_input.get_field_deserializers()
        if self.enroll_action_input:
            return self.enroll_action_input.get_field_deserializers()
        if self.http_action_input:
            return self.http_action_input.get_field_deserializers()
        if self.notify_action_input:
            return self.notify_action_input.get_field_deserializers()
        if self.record_opt_out_action_input:
            return self.record_opt_out_action_input.get_field_deserializers()
        if self.remove_tag_action_input:
            return self.remove_tag_action_input.get_field_deserializers()
        if self.set_field_action_input:
            return self.set_field_action_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.apply_tag_action_input is not None:
            writer.write_object_value(None, self.apply_tag_action_input)
        elif self.enroll_action_input is not None:
            writer.write_object_value(None, self.enroll_action_input)
        elif self.http_action_input is not None:
            writer.write_object_value(None, self.http_action_input)
        elif self.notify_action_input is not None:
            writer.write_object_value(None, self.notify_action_input)
        elif self.record_opt_out_action_input is not None:
            writer.write_object_value(None, self.record_opt_out_action_input)
        elif self.remove_tag_action_input is not None:
            writer.write_object_value(None, self.remove_tag_action_input)
        elif self.set_field_action_input is not None:
            writer.write_object_value(None, self.set_field_action_input)
    

