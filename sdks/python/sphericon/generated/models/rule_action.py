from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .automation_http_header import AutomationHttpHeader
    from .rule_action_type import RuleActionType

@dataclass
class RuleAction(AdditionalDataHolder, BackedModel, Parsable):
    """
    One Action of a Rule, run in order when the Rule fires. A flat shape: tag actions carry the tag name, http actions the call.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Automation to enroll the Contact in, once ever (enroll_automation)
    automation_id: Optional[str] = None
    # Liquid JSON request body (http actions): Contact bindings plus `event.action` and `event.properties`, strings JSON-escaped, up to 64 KiB, must render to valid JSON
    body: Optional[str] = None
    # Remove the signing secret on save (http actions)
    clear_secret: Optional[bool] = None
    # Whether a signing secret is stored (http actions, read only)
    has_secret: Optional[bool] = None
    # Up to 5 request headers (http actions). On read, only the names are returned.
    headers: Optional[list[AutomationHttpHeader]] = None
    # Action id (http actions). Assigned on save; send it back on edit so the action keeps its secrets.
    id: Optional[str] = None
    # Signing secret (http actions): when set, the request is signed with Standard Webhooks. Never returned. Omit it when editing to keep the stored secret.
    secret: Optional[str] = None
    # Tag name to apply to or remove from the Contact (apply_tag and remove_tag)
    tag: Optional[str] = None
    # Action kind
    type: Optional[RuleActionType] = None
    # URL to POST to (http actions). A secret: never returned. Omit it when editing to keep the stored URL. Up to 2 KiB, http or https.
    url: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> RuleAction:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: RuleAction
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return RuleAction()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .automation_http_header import AutomationHttpHeader
        from .rule_action_type import RuleActionType

        from .automation_http_header import AutomationHttpHeader
        from .rule_action_type import RuleActionType

        fields: dict[str, Callable[[Any], None]] = {
            "automationId": lambda n : setattr(self, 'automation_id', n.get_str_value()),
            "body": lambda n : setattr(self, 'body', n.get_str_value()),
            "clearSecret": lambda n : setattr(self, 'clear_secret', n.get_bool_value()),
            "hasSecret": lambda n : setattr(self, 'has_secret', n.get_bool_value()),
            "headers": lambda n : setattr(self, 'headers', n.get_collection_of_object_values(AutomationHttpHeader)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "secret": lambda n : setattr(self, 'secret', n.get_str_value()),
            "tag": lambda n : setattr(self, 'tag', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_enum_value(RuleActionType)),
            "url": lambda n : setattr(self, 'url', n.get_str_value()),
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
        writer.write_str_value("automationId", self.automation_id)
        writer.write_str_value("body", self.body)
        writer.write_bool_value("clearSecret", self.clear_secret)
        writer.write_bool_value("hasSecret", self.has_secret)
        writer.write_collection_of_object_values("headers", self.headers)
        writer.write_str_value("id", self.id)
        writer.write_str_value("secret", self.secret)
        writer.write_str_value("tag", self.tag)
        writer.write_enum_value("type", self.type)
        writer.write_str_value("url", self.url)
        writer.write_additional_data_value(self.additional_data)
    

