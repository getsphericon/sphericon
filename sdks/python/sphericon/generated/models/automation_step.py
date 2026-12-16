from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .apply_tag_step import ApplyTagStep
    from .branch_step import BranchStep
    from .email_step import EmailStep
    from .end_step import EndStep
    from .enroll_step import EnrollStep
    from .http_step import HttpStep
    from .notify_step import NotifyStep
    from .record_opt_out_step import RecordOptOutStep
    from .remove_tag_step import RemoveTagStep
    from .set_field_step import SetFieldStep
    from .sms_step import SmsStep
    from .split_step import SplitStep
    from .telegram_step import TelegramStep
    from .wait_for_event_step import WaitForEventStep
    from .wait_step import WaitStep
    from .wait_until_step import WaitUntilStep

@dataclass
class AutomationStep(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes ApplyTagStep, BranchStep, EmailStep, EndStep, EnrollStep, HttpStep, NotifyStep, RecordOptOutStep, RemoveTagStep, SetFieldStep, SmsStep, SplitStep, TelegramStep, WaitForEventStep, WaitStep, WaitUntilStep
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type ApplyTagStep
    apply_tag_step: Optional[ApplyTagStep] = None
    # Composed type representation for type BranchStep
    branch_step: Optional[BranchStep] = None
    # Composed type representation for type EmailStep
    email_step: Optional[EmailStep] = None
    # Composed type representation for type EndStep
    end_step: Optional[EndStep] = None
    # Composed type representation for type EnrollStep
    enroll_step: Optional[EnrollStep] = None
    # Composed type representation for type HttpStep
    http_step: Optional[HttpStep] = None
    # Composed type representation for type NotifyStep
    notify_step: Optional[NotifyStep] = None
    # Composed type representation for type RecordOptOutStep
    record_opt_out_step: Optional[RecordOptOutStep] = None
    # Composed type representation for type RemoveTagStep
    remove_tag_step: Optional[RemoveTagStep] = None
    # Composed type representation for type SetFieldStep
    set_field_step: Optional[SetFieldStep] = None
    # Composed type representation for type SmsStep
    sms_step: Optional[SmsStep] = None
    # Composed type representation for type SplitStep
    split_step: Optional[SplitStep] = None
    # Composed type representation for type TelegramStep
    telegram_step: Optional[TelegramStep] = None
    # Composed type representation for type WaitForEventStep
    wait_for_event_step: Optional[WaitForEventStep] = None
    # Composed type representation for type WaitStep
    wait_step: Optional[WaitStep] = None
    # Composed type representation for type WaitUntilStep
    wait_until_step: Optional[WaitUntilStep] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationStep:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationStep
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("type")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = AutomationStep()
        if mapping_value and mapping_value.casefold() == "apply_tag".casefold():
            from .apply_tag_step import ApplyTagStep

            result.apply_tag_step = ApplyTagStep()
        elif mapping_value and mapping_value.casefold() == "branch".casefold():
            from .branch_step import BranchStep

            result.branch_step = BranchStep()
        elif mapping_value and mapping_value.casefold() == "email".casefold():
            from .email_step import EmailStep

            result.email_step = EmailStep()
        elif mapping_value and mapping_value.casefold() == "end".casefold():
            from .end_step import EndStep

            result.end_step = EndStep()
        elif mapping_value and mapping_value.casefold() == "enroll".casefold():
            from .enroll_step import EnrollStep

            result.enroll_step = EnrollStep()
        elif mapping_value and mapping_value.casefold() == "http".casefold():
            from .http_step import HttpStep

            result.http_step = HttpStep()
        elif mapping_value and mapping_value.casefold() == "notify".casefold():
            from .notify_step import NotifyStep

            result.notify_step = NotifyStep()
        elif mapping_value and mapping_value.casefold() == "record_opt_out".casefold():
            from .record_opt_out_step import RecordOptOutStep

            result.record_opt_out_step = RecordOptOutStep()
        elif mapping_value and mapping_value.casefold() == "remove_tag".casefold():
            from .remove_tag_step import RemoveTagStep

            result.remove_tag_step = RemoveTagStep()
        elif mapping_value and mapping_value.casefold() == "set_field".casefold():
            from .set_field_step import SetFieldStep

            result.set_field_step = SetFieldStep()
        elif mapping_value and mapping_value.casefold() == "sms".casefold():
            from .sms_step import SmsStep

            result.sms_step = SmsStep()
        elif mapping_value and mapping_value.casefold() == "split".casefold():
            from .split_step import SplitStep

            result.split_step = SplitStep()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from .telegram_step import TelegramStep

            result.telegram_step = TelegramStep()
        elif mapping_value and mapping_value.casefold() == "wait_for_event".casefold():
            from .wait_for_event_step import WaitForEventStep

            result.wait_for_event_step = WaitForEventStep()
        elif mapping_value and mapping_value.casefold() == "wait".casefold():
            from .wait_step import WaitStep

            result.wait_step = WaitStep()
        elif mapping_value and mapping_value.casefold() == "wait_until".casefold():
            from .wait_until_step import WaitUntilStep

            result.wait_until_step = WaitUntilStep()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .apply_tag_step import ApplyTagStep
        from .branch_step import BranchStep
        from .email_step import EmailStep
        from .end_step import EndStep
        from .enroll_step import EnrollStep
        from .http_step import HttpStep
        from .notify_step import NotifyStep
        from .record_opt_out_step import RecordOptOutStep
        from .remove_tag_step import RemoveTagStep
        from .set_field_step import SetFieldStep
        from .sms_step import SmsStep
        from .split_step import SplitStep
        from .telegram_step import TelegramStep
        from .wait_for_event_step import WaitForEventStep
        from .wait_step import WaitStep
        from .wait_until_step import WaitUntilStep

        if self.apply_tag_step:
            return self.apply_tag_step.get_field_deserializers()
        if self.branch_step:
            return self.branch_step.get_field_deserializers()
        if self.email_step:
            return self.email_step.get_field_deserializers()
        if self.end_step:
            return self.end_step.get_field_deserializers()
        if self.enroll_step:
            return self.enroll_step.get_field_deserializers()
        if self.http_step:
            return self.http_step.get_field_deserializers()
        if self.notify_step:
            return self.notify_step.get_field_deserializers()
        if self.record_opt_out_step:
            return self.record_opt_out_step.get_field_deserializers()
        if self.remove_tag_step:
            return self.remove_tag_step.get_field_deserializers()
        if self.set_field_step:
            return self.set_field_step.get_field_deserializers()
        if self.sms_step:
            return self.sms_step.get_field_deserializers()
        if self.split_step:
            return self.split_step.get_field_deserializers()
        if self.telegram_step:
            return self.telegram_step.get_field_deserializers()
        if self.wait_for_event_step:
            return self.wait_for_event_step.get_field_deserializers()
        if self.wait_step:
            return self.wait_step.get_field_deserializers()
        if self.wait_until_step:
            return self.wait_until_step.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.apply_tag_step is not None:
            writer.write_object_value(None, self.apply_tag_step)
        elif self.branch_step is not None:
            writer.write_object_value(None, self.branch_step)
        elif self.email_step is not None:
            writer.write_object_value(None, self.email_step)
        elif self.end_step is not None:
            writer.write_object_value(None, self.end_step)
        elif self.enroll_step is not None:
            writer.write_object_value(None, self.enroll_step)
        elif self.http_step is not None:
            writer.write_object_value(None, self.http_step)
        elif self.notify_step is not None:
            writer.write_object_value(None, self.notify_step)
        elif self.record_opt_out_step is not None:
            writer.write_object_value(None, self.record_opt_out_step)
        elif self.remove_tag_step is not None:
            writer.write_object_value(None, self.remove_tag_step)
        elif self.set_field_step is not None:
            writer.write_object_value(None, self.set_field_step)
        elif self.sms_step is not None:
            writer.write_object_value(None, self.sms_step)
        elif self.split_step is not None:
            writer.write_object_value(None, self.split_step)
        elif self.telegram_step is not None:
            writer.write_object_value(None, self.telegram_step)
        elif self.wait_for_event_step is not None:
            writer.write_object_value(None, self.wait_for_event_step)
        elif self.wait_step is not None:
            writer.write_object_value(None, self.wait_step)
        elif self.wait_until_step is not None:
            writer.write_object_value(None, self.wait_until_step)
    

