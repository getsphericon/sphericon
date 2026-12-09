from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import ComposedTypeWrapper, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .attention_automation_object import AttentionAutomationObject
    from .attention_broadcast_object import AttentionBroadcastObject
    from .attention_integration_object import AttentionIntegrationObject
    from .attention_sending_domain_envelope_object import AttentionSendingDomainEnvelopeObject
    from .attention_sending_domain_object import AttentionSendingDomainObject
    from .attention_webhook_endpoint_object import AttentionWebhookEndpointObject

@dataclass
class AttentionObject(BackedModel, ComposedTypeWrapper, Parsable):
    """
    Composed type wrapper for classes AttentionAutomationObject, AttentionBroadcastObject, AttentionIntegrationObject, AttentionSendingDomainEnvelopeObject, AttentionSendingDomainObject, AttentionWebhookEndpointObject
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Composed type representation for type AttentionAutomationObject
    attention_automation_object: Optional[AttentionAutomationObject] = None
    # Composed type representation for type AttentionBroadcastObject
    attention_broadcast_object: Optional[AttentionBroadcastObject] = None
    # Composed type representation for type AttentionIntegrationObject
    attention_integration_object: Optional[AttentionIntegrationObject] = None
    # Composed type representation for type AttentionSendingDomainEnvelopeObject
    attention_sending_domain_envelope_object: Optional[AttentionSendingDomainEnvelopeObject] = None
    # Composed type representation for type AttentionSendingDomainObject
    attention_sending_domain_object: Optional[AttentionSendingDomainObject] = None
    # Composed type representation for type AttentionWebhookEndpointObject
    attention_webhook_endpoint_object: Optional[AttentionWebhookEndpointObject] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AttentionObject:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AttentionObject
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        try:
            child_node = parse_node.get_child_node("type")
            mapping_value = child_node.get_str_value() if child_node else None
        except AttributeError:
            mapping_value = None
        result = AttentionObject()
        if mapping_value and mapping_value.casefold() == "automation".casefold():
            from .attention_automation_object import AttentionAutomationObject

            result.attention_automation_object = AttentionAutomationObject()
        elif mapping_value and mapping_value.casefold() == "broadcast".casefold():
            from .attention_broadcast_object import AttentionBroadcastObject

            result.attention_broadcast_object = AttentionBroadcastObject()
        elif mapping_value and mapping_value.casefold() == "integration".casefold():
            from .attention_integration_object import AttentionIntegrationObject

            result.attention_integration_object = AttentionIntegrationObject()
        elif mapping_value and mapping_value.casefold() == "sendingDomainEnvelope".casefold():
            from .attention_sending_domain_envelope_object import AttentionSendingDomainEnvelopeObject

            result.attention_sending_domain_envelope_object = AttentionSendingDomainEnvelopeObject()
        elif mapping_value and mapping_value.casefold() == "sendingDomain".casefold():
            from .attention_sending_domain_object import AttentionSendingDomainObject

            result.attention_sending_domain_object = AttentionSendingDomainObject()
        elif mapping_value and mapping_value.casefold() == "webhookEndpoint".casefold():
            from .attention_webhook_endpoint_object import AttentionWebhookEndpointObject

            result.attention_webhook_endpoint_object = AttentionWebhookEndpointObject()
        return result
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .attention_automation_object import AttentionAutomationObject
        from .attention_broadcast_object import AttentionBroadcastObject
        from .attention_integration_object import AttentionIntegrationObject
        from .attention_sending_domain_envelope_object import AttentionSendingDomainEnvelopeObject
        from .attention_sending_domain_object import AttentionSendingDomainObject
        from .attention_webhook_endpoint_object import AttentionWebhookEndpointObject

        if self.attention_automation_object:
            return self.attention_automation_object.get_field_deserializers()
        if self.attention_broadcast_object:
            return self.attention_broadcast_object.get_field_deserializers()
        if self.attention_integration_object:
            return self.attention_integration_object.get_field_deserializers()
        if self.attention_sending_domain_envelope_object:
            return self.attention_sending_domain_envelope_object.get_field_deserializers()
        if self.attention_sending_domain_object:
            return self.attention_sending_domain_object.get_field_deserializers()
        if self.attention_webhook_endpoint_object:
            return self.attention_webhook_endpoint_object.get_field_deserializers()
        return {}
    
    def serialize(self,writer: SerializationWriter) -> None:
        """
        Serializes information the current object
        param writer: Serialization writer to use to serialize this model
        Returns: None
        """
        if writer is None:
            raise TypeError("writer cannot be null.")
        if self.attention_automation_object is not None:
            writer.write_object_value(None, self.attention_automation_object)
        elif self.attention_broadcast_object is not None:
            writer.write_object_value(None, self.attention_broadcast_object)
        elif self.attention_integration_object is not None:
            writer.write_object_value(None, self.attention_integration_object)
        elif self.attention_sending_domain_envelope_object is not None:
            writer.write_object_value(None, self.attention_sending_domain_envelope_object)
        elif self.attention_sending_domain_object is not None:
            writer.write_object_value(None, self.attention_sending_domain_object)
        elif self.attention_webhook_endpoint_object is not None:
            writer.write_object_value(None, self.attention_webhook_endpoint_object)
    

