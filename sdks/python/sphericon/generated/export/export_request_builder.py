from __future__ import annotations
from collections.abc import Callable
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.request_adapter import RequestAdapter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .audit.audit_request_builder import AuditRequestBuilder
    from .contacts.contacts_request_builder import ContactsRequestBuilder
    from .erasures.erasures_request_builder import ErasuresRequestBuilder
    from .events.events_request_builder import EventsRequestBuilder
    from .messages.messages_request_builder import MessagesRequestBuilder
    from .removals.removals_request_builder import RemovalsRequestBuilder

class ExportRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /export
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new ExportRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/export", path_parameters)
    
    @property
    def audit(self) -> AuditRequestBuilder:
        """
        The audit property
        """
        from .audit.audit_request_builder import AuditRequestBuilder

        return AuditRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def contacts(self) -> ContactsRequestBuilder:
        """
        The contacts property
        """
        from .contacts.contacts_request_builder import ContactsRequestBuilder

        return ContactsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def erasures(self) -> ErasuresRequestBuilder:
        """
        The erasures property
        """
        from .erasures.erasures_request_builder import ErasuresRequestBuilder

        return ErasuresRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def events(self) -> EventsRequestBuilder:
        """
        The events property
        """
        from .events.events_request_builder import EventsRequestBuilder

        return EventsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def messages(self) -> MessagesRequestBuilder:
        """
        The messages property
        """
        from .messages.messages_request_builder import MessagesRequestBuilder

        return MessagesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def removals(self) -> RemovalsRequestBuilder:
        """
        The removals property
        """
        from .removals.removals_request_builder import RemovalsRequestBuilder

        return RemovalsRequestBuilder(self.request_adapter, self.path_parameters)
    

