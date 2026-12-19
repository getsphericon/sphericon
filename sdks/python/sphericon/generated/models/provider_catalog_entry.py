from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .provider_capability import ProviderCapability
    from .provider_category import ProviderCategory
    from .provider_maturity import ProviderMaturity
    from .provider_setup import ProviderSetup
    from .provider_unsupported import ProviderUnsupported

@dataclass
class ProviderCatalogEntry(AdditionalDataHolder, BackedModel, Parsable):
    """
    Installed Provider metadata independent of any connected account.
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The accountSchema property
    account_schema: Optional[str] = None
    # The capabilities property
    capabilities: Optional[list[ProviderCapability]] = None
    # The categories property
    categories: Optional[list[ProviderCategory]] = None
    # The description property
    description: Optional[str] = None
    # The displayName property
    display_name: Optional[str] = None
    # The documentationUrl property
    documentation_url: Optional[str] = None
    # The selected adapter is available and supports Event source intake.
    event_source_available: Optional[bool] = None
    # The iconUrl property
    icon_url: Optional[str] = None
    # How far the adapter is along; absent when its manifest names none.
    maturity: Optional[ProviderMaturity] = None
    # The providerId property
    provider_id: Optional[str] = None
    # How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter's manifest or its executor holds it back.
    setup: Optional[ProviderSetup] = None
    # The setupInstructions property
    setup_instructions: Optional[str] = None
    # The smsSendSchema property
    sms_send_schema: Optional[str] = None
    # Present when `setup` is `unsupportedProvider` because of a setup schema.
    unsupported: Optional[ProviderUnsupported] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ProviderCatalogEntry:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ProviderCatalogEntry
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ProviderCatalogEntry()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .provider_capability import ProviderCapability
        from .provider_category import ProviderCategory
        from .provider_maturity import ProviderMaturity
        from .provider_setup import ProviderSetup
        from .provider_unsupported import ProviderUnsupported

        from .provider_capability import ProviderCapability
        from .provider_category import ProviderCategory
        from .provider_maturity import ProviderMaturity
        from .provider_setup import ProviderSetup
        from .provider_unsupported import ProviderUnsupported

        fields: dict[str, Callable[[Any], None]] = {
            "accountSchema": lambda n : setattr(self, 'account_schema', n.get_str_value()),
            "capabilities": lambda n : setattr(self, 'capabilities', n.get_collection_of_enum_values(ProviderCapability)),
            "categories": lambda n : setattr(self, 'categories', n.get_collection_of_enum_values(ProviderCategory)),
            "description": lambda n : setattr(self, 'description', n.get_str_value()),
            "displayName": lambda n : setattr(self, 'display_name', n.get_str_value()),
            "documentationUrl": lambda n : setattr(self, 'documentation_url', n.get_str_value()),
            "eventSourceAvailable": lambda n : setattr(self, 'event_source_available', n.get_bool_value()),
            "iconUrl": lambda n : setattr(self, 'icon_url', n.get_str_value()),
            "maturity": lambda n : setattr(self, 'maturity', n.get_enum_value(ProviderMaturity)),
            "providerId": lambda n : setattr(self, 'provider_id', n.get_str_value()),
            "setup": lambda n : setattr(self, 'setup', n.get_enum_value(ProviderSetup)),
            "setupInstructions": lambda n : setattr(self, 'setup_instructions', n.get_str_value()),
            "smsSendSchema": lambda n : setattr(self, 'sms_send_schema', n.get_str_value()),
            "unsupported": lambda n : setattr(self, 'unsupported', n.get_object_value(ProviderUnsupported)),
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
        writer.write_str_value("accountSchema", self.account_schema)
        writer.write_collection_of_enum_values("capabilities", self.capabilities)
        writer.write_collection_of_enum_values("categories", self.categories)
        writer.write_str_value("description", self.description)
        writer.write_str_value("displayName", self.display_name)
        writer.write_str_value("documentationUrl", self.documentation_url)
        writer.write_bool_value("eventSourceAvailable", self.event_source_available)
        writer.write_str_value("iconUrl", self.icon_url)
        writer.write_enum_value("maturity", self.maturity)
        writer.write_str_value("providerId", self.provider_id)
        writer.write_enum_value("setup", self.setup)
        writer.write_str_value("setupInstructions", self.setup_instructions)
        writer.write_str_value("smsSendSchema", self.sms_send_schema)
        writer.write_object_value("unsupported", self.unsupported)
        writer.write_additional_data_value(self.additional_data)
    

