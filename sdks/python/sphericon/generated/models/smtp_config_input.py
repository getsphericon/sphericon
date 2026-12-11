from __future__ import annotations
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.serialization import Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .smtp_config_input_from_name import SmtpConfigInput_fromName
    from .smtp_config_input_kind import SmtpConfigInput_kind
    from .smtp_config_input_password import SmtpConfigInput_password
    from .smtp_config_input_username import SmtpConfigInput_username

@dataclass
class SmtpConfigInput(BackedModel, Parsable):
    """
    SMTP credentials
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # The from property
    from_: Optional[str] = None
    # The fromName property
    from_name: Optional[SmtpConfigInput_fromName] = None
    # The server's host name
    host: Optional[str] = None
    # The kind property
    kind: Optional[SmtpConfigInput_kind] = None
    # The password property
    password: Optional[SmtpConfigInput_password] = None
    # The port property
    port: Optional[int] = None
    # The username property
    username: Optional[SmtpConfigInput_username] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> SmtpConfigInput:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: SmtpConfigInput
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return SmtpConfigInput()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .smtp_config_input_from_name import SmtpConfigInput_fromName
        from .smtp_config_input_kind import SmtpConfigInput_kind
        from .smtp_config_input_password import SmtpConfigInput_password
        from .smtp_config_input_username import SmtpConfigInput_username

        from .smtp_config_input_from_name import SmtpConfigInput_fromName
        from .smtp_config_input_kind import SmtpConfigInput_kind
        from .smtp_config_input_password import SmtpConfigInput_password
        from .smtp_config_input_username import SmtpConfigInput_username

        fields: dict[str, Callable[[Any], None]] = {
            "from": lambda n : setattr(self, 'from_', n.get_str_value()),
            "fromName": lambda n : setattr(self, 'from_name', n.get_object_value(SmtpConfigInput_fromName)),
            "host": lambda n : setattr(self, 'host', n.get_str_value()),
            "kind": lambda n : setattr(self, 'kind', n.get_enum_value(SmtpConfigInput_kind)),
            "password": lambda n : setattr(self, 'password', n.get_object_value(SmtpConfigInput_password)),
            "port": lambda n : setattr(self, 'port', n.get_int_value()),
            "username": lambda n : setattr(self, 'username', n.get_object_value(SmtpConfigInput_username)),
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
        writer.write_str_value("from", self.from_)
        writer.write_object_value("fromName", self.from_name)
        writer.write_str_value("host", self.host)
        writer.write_enum_value("kind", self.kind)
        writer.write_object_value("password", self.password)
        writer.write_int_value("port", self.port)
        writer.write_object_value("username", self.username)
    

