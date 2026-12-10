from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .api_token_scope import ApiTokenScope
    from .api_version import ApiVersion
    from .timestamp import Timestamp

@dataclass
class ApiTokenInfo(AdditionalDataHolder, BackedModel, Parsable):
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # The version of the API the token was created at and pins (ADR 0222): a request that sends no`Sphericon-Version` is answered at it
    api_version: Optional[ApiVersion] = None
    # The createdAt property
    created_at: Optional[datetime.datetime] = None
    # The expiresAt property
    expires_at: Optional[Timestamp] = None
    # A primary key, written as a decimal string so JavaScript never rounds it. The formatmakes the Go servers parse it into an int64: a malformed id is refused as a 400 beforea handler runs. The pattern says the same in the contract, so a client (or a fuzzer) cantell a malformed id from a valid one without trying it: a key is positive and writtenwithout leading zeros, and eighteen digits is the most it reaches, so every id the schemaadmits fits an int64.
    id: Optional[str] = None
    # The lastUsedAt property
    last_used_at: Optional[Timestamp] = None
    # The name property
    name: Optional[str] = None
    # The revokedAt property
    revoked_at: Optional[Timestamp] = None
    # The scopes property
    scopes: Optional[list[ApiTokenScope]] = None
    # The updatedAt property
    updated_at: Optional[datetime.datetime] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ApiTokenInfo:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ApiTokenInfo
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ApiTokenInfo()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .api_token_scope import ApiTokenScope
        from .api_version import ApiVersion
        from .timestamp import Timestamp

        from .api_token_scope import ApiTokenScope
        from .api_version import ApiVersion
        from .timestamp import Timestamp

        fields: dict[str, Callable[[Any], None]] = {
            "apiVersion": lambda n : setattr(self, 'api_version', n.get_enum_value(ApiVersion)),
            "createdAt": lambda n : setattr(self, 'created_at', n.get_datetime_value()),
            "expiresAt": lambda n : setattr(self, 'expires_at', n.get_object_value(Timestamp)),
            "id": lambda n : setattr(self, 'id', n.get_str_value()),
            "lastUsedAt": lambda n : setattr(self, 'last_used_at', n.get_object_value(Timestamp)),
            "name": lambda n : setattr(self, 'name', n.get_str_value()),
            "revokedAt": lambda n : setattr(self, 'revoked_at', n.get_object_value(Timestamp)),
            "scopes": lambda n : setattr(self, 'scopes', n.get_collection_of_enum_values(ApiTokenScope)),
            "updatedAt": lambda n : setattr(self, 'updated_at', n.get_datetime_value()),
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
        writer.write_enum_value("apiVersion", self.api_version)
        writer.write_datetime_value("createdAt", self.created_at)
        writer.write_object_value("expiresAt", self.expires_at)
        writer.write_str_value("id", self.id)
        writer.write_object_value("lastUsedAt", self.last_used_at)
        writer.write_str_value("name", self.name)
        writer.write_object_value("revokedAt", self.revoked_at)
        writer.write_collection_of_enum_values("scopes", self.scopes)
        writer.write_datetime_value("updatedAt", self.updated_at)
        writer.write_additional_data_value(self.additional_data)
    

