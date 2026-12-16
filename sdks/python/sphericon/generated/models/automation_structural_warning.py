from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union
from uuid import UUID

if TYPE_CHECKING:
    from .automation_structural_warning_code import AutomationStructuralWarningCode
    from .automation_warning_setting import AutomationWarningSetting

@dataclass
class AutomationStructuralWarning(AdditionalDataHolder, BackedModel, Parsable):
    """
    Advice computed from this version's definition. A warning alone never blocks Publish.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The structure that was found
    code: Optional[AutomationStructuralWarningCode] = None
    # The setting to review, when the warning refers to a setting
    setting: Optional[AutomationWarningSetting] = None
    # The Step to review, when the warning refers to a Step
    step_id: Optional[UUID] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AutomationStructuralWarning:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AutomationStructuralWarning
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AutomationStructuralWarning()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_structural_warning_code import AutomationStructuralWarningCode
        from .automation_warning_setting import AutomationWarningSetting

        from .automation_structural_warning_code import AutomationStructuralWarningCode
        from .automation_warning_setting import AutomationWarningSetting

        fields: dict[str, Callable[[Any], None]] = {
            "code": lambda n : setattr(self, 'code', n.get_enum_value(AutomationStructuralWarningCode)),
            "setting": lambda n : setattr(self, 'setting', n.get_enum_value(AutomationWarningSetting)),
            "stepId": lambda n : setattr(self, 'step_id', n.get_uuid_value()),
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
        writer.write_enum_value("code", self.code)
        writer.write_enum_value("setting", self.setting)
        writer.write_uuid_value("stepId", self.step_id)
        writer.write_additional_data_value(self.additional_data)
    

