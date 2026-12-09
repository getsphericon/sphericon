from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .engagement_tracking_decision import EngagementTrackingDecision
    from .sending_rules import SendingRules
    from .workspace_resource_postal_address import WorkspaceResource_postalAddress
    from .workspace_resource_send_cap import WorkspaceResource_sendCap

@dataclass
class WorkspaceResource(AdditionalDataHolder, BackedModel, Parsable):
    """
    The Workspace the token acts in
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The Engagement tracking default (ADR 0120): whether a Destination with no Engagement trackingconsent recorded has its opens and clicks tracked. Read-only: only a person changes it, in theconsole's Workspace settings.
    engagement_tracking_default: Optional[EngagementTrackingDecision] = None
    # The Workspace id: its short opaque public address
    id: Optional[str] = None
    # Whether the click of a tracked link adds a Link identity token to a destination on one of`linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to therecipient's contact. Read-only: only a person changes it, in the console's tracking settings.
    link_identity_enabled: Optional[bool] = None
    # The hostnames of the Workspace's own sites a Link identity token may be added to a link of
    link_identity_hosts: Optional[list[str]] = None
    # Display name
    name: Optional[str] = None
    # The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console's Workspace settings.
    postal_address: Optional[WorkspaceResource_postalAddress] = None
    # Whether email reaches an address only once it holds a Confirmation (confirmed opt-in, ADR0013); off, email is single opt-in by the Workspace's choice. Read-only: only a person turns iton, in the console's Workspace settings, affirming that the current mailable list consented.
    require_confirmed_opt_in: Optional[bool] = None
    # The revision of the Workspace this answer shows (ADR 0119)
    revision: Optional[int] = None
    # The Send cap the platform set on the Workspace, with its sends over the last 24 hours; nullwhen no Send cap applies
    send_cap: Optional[WorkspaceResource_sendCap] = None
    # The Workspace's sending rules (ADR 0134, ADR 0137): its Frequency caps and its Sending windows.Read-only: only a person changes them, in the console's Workspace settings.
    sending_rules: Optional[SendingRules] = None
    # The IANA time zone every analytics report counts its days in (ADR 0057)
    timezone: Optional[str] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> WorkspaceResource:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: WorkspaceResource
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return WorkspaceResource()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .engagement_tracking_decision import EngagementTrackingDecision
        from .sending_rules import SendingRules
        from .workspace_resource_postal_address import WorkspaceResource_postalAddress
        from .workspace_resource_send_cap import WorkspaceResource_sendCap

        from .engagement_tracking_decision import EngagementTrackingDecision
        from .sending_rules import SendingRules
        from .workspace_resource_postal_address import WorkspaceResource_postalAddress
        from .workspace_resource_send_cap import WorkspaceResource_sendCap

        fields: dict[str, Callable[[Any], None]] = {
            "engagementTrackingDefault": lambda n : setattr(self, 'engagement_tracking_default', n.get_enum_value(EngagementTrackingDecision)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "linkIdentityEnabled": lambda n : setattr(self, 'link_identity_enabled', n.get_bool_value()),
            "linkIdentityHosts": lambda n : setattr(self, 'link_identity_hosts', n.get_collection_of_primitive_values(str)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "postalAddress": lambda n : setattr(self, 'postal_address', n.get_object_value(WorkspaceResource_postalAddress)),
            "requireConfirmedOptIn": lambda n : setattr(self, 'require_confirmed_opt_in', n.get_bool_value()),
            "revision": lambda n : setattr(self, 'revision', n.get_int_value()),
            "sendCap": lambda n : setattr(self, 'send_cap', n.get_object_value(WorkspaceResource_sendCap)),
            "sendingRules": lambda n : setattr(self, 'sending_rules', n.get_object_value(SendingRules)),
            "timezone": lambda n : setattr(self, 'timezone', n.get_str_value()),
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
        writer.write_enum_value("engagementTrackingDefault", self.engagement_tracking_default)
        writer.write_str_value("id", self.id)
        writer.write_bool_value("linkIdentityEnabled", self.link_identity_enabled)
        writer.write_collection_of_primitive_values("linkIdentityHosts", self.link_identity_hosts)
        writer.write_str_value("name", self.name)
        writer.write_object_value("postalAddress", self.postal_address)
        writer.write_bool_value("requireConfirmedOptIn", self.require_confirmed_opt_in)
        writer.write_int_value("revision", self.revision)
        writer.write_object_value("sendCap", self.send_cap)
        writer.write_object_value("sendingRules", self.sending_rules)
        writer.write_str_value("timezone", self.timezone)
        writer.write_additional_data_value(self.additional_data)
    

