from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .apply_tag_step_input import ApplyTagStepInput
    from .branch_step_input import BranchStepInput
    from .email_step_input import EmailStepInput
    from .end_step_input import EndStepInput
    from .enroll_step_input import EnrollStepInput
    from .http_step_input import HttpStepInput
    from .notify_step_input import NotifyStepInput
    from .record_opt_out_step_input import RecordOptOutStepInput
    from .remove_tag_step_input import RemoveTagStepInput
    from .set_field_step_input import SetFieldStepInput
    from .sms_step_input import SmsStepInput
    from .split_step_input import SplitStepInput
    from .telegram_step_input import TelegramStepInput
    from .wait_for_event_step_input import WaitForEventStepInput
    from .wait_step_input import WaitStepInput
    from .wait_until_step_input import WaitUntilStepInput

@dataclass
class AutomationStepInput(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ApplyTagStepInput, BranchStepInput, EmailStepInput, EndStepInput, EnrollStepInput, HttpStepInput, NotifyStepInput, RecordOptOutStepInput, RemoveTagStepInput, SetFieldStepInput, SmsStepInput, SplitStepInput, TelegramStepInput, WaitForEventStepInput, WaitStepInput, WaitUntilStepInput
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ApplyTagStepInput
    apply_tag_step_input: Optional[ApplyTagStepInput] = None
    # Composed type representation for type BranchStepInput
    branch_step_input: Optional[BranchStepInput] = None
    # Composed type representation for type EmailStepInput
    email_step_input: Optional[EmailStepInput] = None
    # Composed type representation for type EndStepInput
    end_step_input: Optional[EndStepInput] = None
    # Composed type representation for type EnrollStepInput
    enroll_step_input: Optional[EnrollStepInput] = None
    # Composed type representation for type HttpStepInput
    http_step_input: Optional[HttpStepInput] = None
    # Composed type representation for type NotifyStepInput
    notify_step_input: Optional[NotifyStepInput] = None
    # Composed type representation for type RecordOptOutStepInput
    record_opt_out_step_input: Optional[RecordOptOutStepInput] = None
    # Composed type representation for type RemoveTagStepInput
    remove_tag_step_input: Optional[RemoveTagStepInput] = None
    # Composed type representation for type SetFieldStepInput
    set_field_step_input: Optional[SetFieldStepInput] = None
    # Composed type representation for type SmsStepInput
    sms_step_input: Optional[SmsStepInput] = None
    # Composed type representation for type SplitStepInput
    split_step_input: Optional[SplitStepInput] = None
    # Composed type representation for type TelegramStepInput
    telegram_step_input: Optional[TelegramStepInput] = None
    # Composed type representation for type WaitForEventStepInput
    wait_for_event_step_input: Optional[WaitForEventStepInput] = None
    # Composed type representation for type WaitStepInput
    wait_step_input: Optional[WaitStepInput] = None
    # Composed type representation for type WaitUntilStepInput
    wait_until_step_input: Optional[WaitUntilStepInput] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationStepInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationStepInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("type")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = AutomationStepInput()
        if mapping_value and mapping_value.casefold() == "apply_tag".casefold():
            from .apply_tag_step_input import ApplyTagStepInput

            result.apply_tag_step_input = ApplyTagStepInput()
        elif mapping_value and mapping_value.casefold() == "branch".casefold():
            from .branch_step_input import BranchStepInput

            result.branch_step_input = BranchStepInput()
        elif mapping_value and mapping_value.casefold() == "email".casefold():
            from .email_step_input import EmailStepInput

            result.email_step_input = EmailStepInput()
        elif mapping_value and mapping_value.casefold() == "end".casefold():
            from .end_step_input import EndStepInput

            result.end_step_input = EndStepInput()
        elif mapping_value and mapping_value.casefold() == "enroll".casefold():
            from .enroll_step_input import EnrollStepInput

            result.enroll_step_input = EnrollStepInput()
        elif mapping_value and mapping_value.casefold() == "http".casefold():
            from .http_step_input import HttpStepInput

            result.http_step_input = HttpStepInput()
        elif mapping_value and mapping_value.casefold() == "notify".casefold():
            from .notify_step_input import NotifyStepInput

            result.notify_step_input = NotifyStepInput()
        elif mapping_value and mapping_value.casefold() == "record_opt_out".casefold():
            from .record_opt_out_step_input import RecordOptOutStepInput

            result.record_opt_out_step_input = RecordOptOutStepInput()
        elif mapping_value and mapping_value.casefold() == "remove_tag".casefold():
            from .remove_tag_step_input import RemoveTagStepInput

            result.remove_tag_step_input = RemoveTagStepInput()
        elif mapping_value and mapping_value.casefold() == "set_field".casefold():
            from .set_field_step_input import SetFieldStepInput

            result.set_field_step_input = SetFieldStepInput()
        elif mapping_value and mapping_value.casefold() == "sms".casefold():
            from .sms_step_input import SmsStepInput

            result.sms_step_input = SmsStepInput()
        elif mapping_value and mapping_value.casefold() == "split".casefold():
            from .split_step_input import SplitStepInput

            result.split_step_input = SplitStepInput()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from .telegram_step_input import TelegramStepInput

            result.telegram_step_input = TelegramStepInput()
        elif mapping_value and mapping_value.casefold() == "wait_for_event".casefold():
            from .wait_for_event_step_input import WaitForEventStepInput

            result.wait_for_event_step_input = WaitForEventStepInput()
        elif mapping_value and mapping_value.casefold() == "wait".casefold():
            from .wait_step_input import WaitStepInput

            result.wait_step_input = WaitStepInput()
        elif mapping_value and mapping_value.casefold() == "wait_until".casefold():
            from .wait_until_step_input import WaitUntilStepInput

            result.wait_until_step_input = WaitUntilStepInput()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .apply_tag_step_input import ApplyTagStepInput
        from .branch_step_input import BranchStepInput
        from .email_step_input import EmailStepInput
        from .end_step_input import EndStepInput
        from .enroll_step_input import EnrollStepInput
        from .http_step_input import HttpStepInput
        from .notify_step_input import NotifyStepInput
        from .record_opt_out_step_input import RecordOptOutStepInput
        from .remove_tag_step_input import RemoveTagStepInput
        from .set_field_step_input import SetFieldStepInput
        from .sms_step_input import SmsStepInput
        from .split_step_input import SplitStepInput
        from .telegram_step_input import TelegramStepInput
        from .wait_for_event_step_input import WaitForEventStepInput
        from .wait_step_input import WaitStepInput
        from .wait_until_step_input import WaitUntilStepInput

        if self.apply_tag_step_input:
            return self.apply_tag_step_input.get_field_deserializers()
        if self.branch_step_input:
            return self.branch_step_input.get_field_deserializers()
        if self.email_step_input:
            return self.email_step_input.get_field_deserializers()
        if self.end_step_input:
            return self.end_step_input.get_field_deserializers()
        if self.enroll_step_input:
            return self.enroll_step_input.get_field_deserializers()
        if self.http_step_input:
            return self.http_step_input.get_field_deserializers()
        if self.notify_step_input:
            return self.notify_step_input.get_field_deserializers()
        if self.record_opt_out_step_input:
            return self.record_opt_out_step_input.get_field_deserializers()
        if self.remove_tag_step_input:
            return self.remove_tag_step_input.get_field_deserializers()
        if self.set_field_step_input:
            return self.set_field_step_input.get_field_deserializers()
        if self.sms_step_input:
            return self.sms_step_input.get_field_deserializers()
        if self.split_step_input:
            return self.split_step_input.get_field_deserializers()
        if self.telegram_step_input:
            return self.telegram_step_input.get_field_deserializers()
        if self.wait_for_event_step_input:
            return self.wait_for_event_step_input.get_field_deserializers()
        if self.wait_step_input:
            return self.wait_step_input.get_field_deserializers()
        if self.wait_until_step_input:
            return self.wait_until_step_input.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.apply_tag_step_input is not None:
            writer.write_object_value(None, self.apply_tag_step_input)
        elif self.branch_step_input is not None:
            writer.write_object_value(None, self.branch_step_input)
        elif self.email_step_input is not None:
            writer.write_object_value(None, self.email_step_input)
        elif self.end_step_input is not None:
            writer.write_object_value(None, self.end_step_input)
        elif self.enroll_step_input is not None:
            writer.write_object_value(None, self.enroll_step_input)
        elif self.http_step_input is not None:
            writer.write_object_value(None, self.http_step_input)
        elif self.notify_step_input is not None:
            writer.write_object_value(None, self.notify_step_input)
        elif self.record_opt_out_step_input is not None:
            writer.write_object_value(None, self.record_opt_out_step_input)
        elif self.remove_tag_step_input is not None:
            writer.write_object_value(None, self.remove_tag_step_input)
        elif self.set_field_step_input is not None:
            writer.write_object_value(None, self.set_field_step_input)
        elif self.sms_step_input is not None:
            writer.write_object_value(None, self.sms_step_input)
        elif self.split_step_input is not None:
            writer.write_object_value(None, self.split_step_input)
        elif self.telegram_step_input is not None:
            writer.write_object_value(None, self.telegram_step_input)
        elif self.wait_for_event_step_input is not None:
            writer.write_object_value(None, self.wait_for_event_step_input)
        elif self.wait_step_input is not None:
            writer.write_object_value(None, self.wait_step_input)
        elif self.wait_until_step_input is not None:
            writer.write_object_value(None, self.wait_until_step_input)
    

