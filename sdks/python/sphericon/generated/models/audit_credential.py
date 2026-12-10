from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .audit_credential_client_host import AuditCredential_clientHost
    from .audit_credential_client_name import AuditCredential_clientName
    from .audit_credential_kind import AuditCredentialKind
    from .audit_credential_token_id import AuditCredential_tokenId
    from .audit_credential_token_name import AuditCredential_tokenName

@dataclass
class AuditCredential(AdditionalDataHolder, BackedModel, Parsable):
    """
    The credential an audited change was made with, which tells an agent from a person
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The host of an Agent connection client's id, known only when that id is the URL of a Client ID Metadata Document; null for a dynamically registered client and any other credential
    client_host: Optional[AuditCredential_clientHost] = None
    # An Agent connection's client name, as the client declared it when the entry was written; null for any other credential
    client_name: Optional[AuditCredential_clientName] = None
    # What the actor acted with; a Personal token and an Agent connection act as their User
    kind: Optional[AuditCredentialKind] = None
    # The token's id; null for a session
    token_id: Optional[AuditCredential_tokenId] = None
    # Name snapshot of the token taken when the entry was written; null for a session
    token_name: Optional[AuditCredential_tokenName] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> AuditCredential:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: AuditCredential
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return AuditCredential()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .audit_credential_client_host import AuditCredential_clientHost
        from .audit_credential_client_name import AuditCredential_clientName
        from .audit_credential_kind import AuditCredentialKind
        from .audit_credential_token_id import AuditCredential_tokenId
        from .audit_credential_token_name import AuditCredential_tokenName

        from .audit_credential_client_host import AuditCredential_clientHost
        from .audit_credential_client_name import AuditCredential_clientName
        from .audit_credential_kind import AuditCredentialKind
        from .audit_credential_token_id import AuditCredential_tokenId
        from .audit_credential_token_name import AuditCredential_tokenName

        fields: dict[str, Callable[[Any], None]] = {
            "clientHost": lambda n : setattr(self, 'client_host', n.get_object_value(AuditCredential_clientHost)),
            "clientName": lambda n : setattr(self, 'client_name', n.get_object_value(AuditCredential_clientName)),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(AuditCredentialKind)),
            "tokenId": lambda n : setattr(self, 'token_id', n.get_object_value(AuditCredential_tokenId)),
            "tokenName": lambda n : setattr(self, 'token_name', n.get_object_value(AuditCredential_tokenName)),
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
        writer.write_object_value("clientHost", self.client_host)
        writer.write_object_value("clientName", self.client_name)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("tokenId", self.token_id)
        writer.write_object_value("tokenName", self.token_name)
        writer.write_additional_data_value(self.additional_data)
    

