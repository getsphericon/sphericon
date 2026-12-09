from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.api_error import APIError
from kiota_abstractions.serialization import AdditionalDataHolder, Parsable, ParseNode, SerializationWriter
from kiota_abstractions.store import BackedModel, BackingStore, BackingStoreFactorySingleton
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .problem_code import ProblemCode
    from .problem_debug import ProblemDebug
    from .problem_details_errors import ProblemDetails_errors
    from .problem_details_fields import ProblemDetails_fields
    from .sole_owned_workspace import SoleOwnedWorkspace
    from .used_by import UsedBy

@dataclass
class ProblemDetails(APIError, AdditionalDataHolder, BackedModel, Parsable):
    """
    RFC 7807 Problem Details
    """
    # Stores model information.
    backing_store: BackingStore = field(default_factory=BackingStoreFactorySingleton(backing_store_factory=None).backing_store_factory.create_backing_store, repr=False)

    # Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
    additional_data: dict[str, Any] = field(default_factory=dict)
    # Why the request was refused, when the client should act on it
    code: Optional[ProblemCode] = None
    # Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`)
    debug: Optional[ProblemDebug] = None
    # A human-readable explanation specific to this occurrence
    detail: Optional[str] = None
    # Validation errors grouped by field, each keyed by the field's path in the request: its keys joined by dots and an array item's index in brackets (`entries[1].name`)
    errors: Optional[ProblemDetails_errors] = None
    # Field validation errors
    fields: Optional[ProblemDetails_fields] = None
    # Form-level validation error
    form: Optional[str] = None
    # A URI reference that identifies the specific occurrence
    instance: Optional[str] = None
    # The address's next available verification mail request time on a Sign-up or resend refusal (ADR 0223)
    next_request_at: Optional[datetime.datetime] = None
    # Seconds to wait before retrying; set on a 429 so a client that only sees the body can show the wait
    retry_after: Optional[int] = None
    # HTTP status code
    status: Optional[int] = None
    # A short, human-readable summary of the problem type
    title: Optional[str] = None
    # A URI reference that identifies the problem type
    type: Optional[str] = None
    # A removal refused because live work still uses the row (a 409, ADR 0049): the rows thatuse it, never empty
    used_by: Optional[list[UsedBy]] = None
    # A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, eachhanded over or deleted first; empty when the refusal is another rule's
    workspaces: Optional[list[SoleOwnedWorkspace]] = None
    
    @staticmethod
    def create_from_discriminator_value(parse_node: ParseNode) -> ProblemDetails:
        """
        Creates a new instance of the appropriate class based on discriminator value
        param parse_node: The parse node to use to read the discriminator value and create the object
        Returns: ProblemDetails
        """
        if parse_node is None:
            raise TypeError("parse_node cannot be null.")
        return ProblemDetails()
    
    def get_field_deserializers(self,) -> dict[str, Callable[[ParseNode], None]]:
        """
        The deserialization information for the current model
        Returns: dict[str, Callable[[ParseNode], None]]
        """
        from .problem_code import ProblemCode
        from .problem_debug import ProblemDebug
        from .problem_details_errors import ProblemDetails_errors
        from .problem_details_fields import ProblemDetails_fields
        from .sole_owned_workspace import SoleOwnedWorkspace
        from .used_by import UsedBy

        from .problem_code import ProblemCode
        from .problem_debug import ProblemDebug
        from .problem_details_errors import ProblemDetails_errors
        from .problem_details_fields import ProblemDetails_fields
        from .sole_owned_workspace import SoleOwnedWorkspace
        from .used_by import UsedBy

        fields: dict[str, Callable[[Any], None]] = {
            "code": lambda n : setattr(self, 'code', n.get_enum_value(ProblemCode)),
            "debug": lambda n : setattr(self, 'debug', n.get_object_value(ProblemDebug)),
            "detail": lambda n : setattr(self, 'detail', n.get_str_value()),
            "errors": lambda n : setattr(self, 'errors', n.get_object_value(ProblemDetails_errors)),
            "fields": lambda n : setattr(self, 'fields', n.get_object_value(ProblemDetails_fields)),
            "form": lambda n : setattr(self, 'form', n.get_str_value()),
            "instance": lambda n : setattr(self, 'instance', n.get_str_value()),
            "nextRequestAt": lambda n : setattr(self, 'next_request_at', n.get_datetime_value()),
            "retryAfter": lambda n : setattr(self, 'retry_after', n.get_int_value()),
            "status": lambda n : setattr(self, 'status', n.get_int_value()),
            "title": lambda n : setattr(self, 'title', n.get_str_value()),
            "type": lambda n : setattr(self, 'type', n.get_str_value()),
            "usedBy": lambda n : setattr(self, 'used_by', n.get_collection_of_object_values(UsedBy)),
            "workspaces": lambda n : setattr(self, 'workspaces', n.get_collection_of_object_values(SoleOwnedWorkspace)),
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
        writer.write_object_value("debug", self.debug)
        writer.write_str_value("detail", self.detail)
        writer.write_object_value("errors", self.errors)
        writer.write_object_value("fields", self.fields)
        writer.write_str_value("form", self.form)
        writer.write_str_value("instance", self.instance)
        writer.write_datetime_value("nextRequestAt", self.next_request_at)
        writer.write_int_value("retryAfter", self.retry_after)
        writer.write_int_value("status", self.status)
        writer.write_str_value("title", self.title)
        writer.write_str_value("type", self.type)
        writer.write_collection_of_object_values("usedBy", self.used_by)
        writer.write_collection_of_object_values("workspaces", self.workspaces)
        writer.write_additional_data_value(self.additional_data)
    
    @property
    def primary_message(self) -> Optional[str]:
        """
        The primary error message.
        """
        return super().message

