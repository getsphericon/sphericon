from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_email_figures import AutomationEmailFigures
    from .automation_sms_figures import AutomationSmsFigures
    from .automation_telegram_figures import AutomationTelegramFigures

@dataclass
class AutomationChannelFigures(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AutomationEmailFigures, AutomationSmsFigures, AutomationTelegramFigures
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AutomationEmailFigures
    automation_email_figures: Optional[AutomationEmailFigures] = None
    # Composed type representation for type AutomationSmsFigures
    automation_sms_figures: Optional[AutomationSmsFigures] = None
    # Composed type representation for type AutomationTelegramFigures
    automation_telegram_figures: Optional[AutomationTelegramFigures] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationChannelFigures:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationChannelFigures
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("channel")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = AutomationChannelFigures()
        if mapping_value and mapping_value.casefold() == "email".casefold():
            from .automation_email_figures import AutomationEmailFigures

            result.automation_email_figures = AutomationEmailFigures()
        elif mapping_value and mapping_value.casefold() == "sms".casefold():
            from .automation_sms_figures import AutomationSmsFigures

            result.automation_sms_figures = AutomationSmsFigures()
        elif mapping_value and mapping_value.casefold() == "telegram".casefold():
            from .automation_telegram_figures import AutomationTelegramFigures

            result.automation_telegram_figures = AutomationTelegramFigures()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_email_figures import AutomationEmailFigures
        from .automation_sms_figures import AutomationSmsFigures
        from .automation_telegram_figures import AutomationTelegramFigures

        if self.automation_email_figures:
            return self.automation_email_figures.get_field_deserializers()
        if self.automation_sms_figures:
            return self.automation_sms_figures.get_field_deserializers()
        if self.automation_telegram_figures:
            return self.automation_telegram_figures.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.automation_email_figures is not None:
            writer.write_object_value(None, self.automation_email_figures)
        elif self.automation_sms_figures is not None:
            writer.write_object_value(None, self.automation_sms_figures)
        elif self.automation_telegram_figures is not None:
            writer.write_object_value(None, self.automation_telegram_figures)
    

