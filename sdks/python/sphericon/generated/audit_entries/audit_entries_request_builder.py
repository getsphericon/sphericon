from __future__ import annotations
import datetime
from collections.abc import Callable
from dataclasses import dataclass, field
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.base_request_configuration import RequestConfiguration
from kiota_abstractions.default_query_parameters import QueryParameters
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.method import Method
from kiota_abstractions.request_adapter import RequestAdapter
from kiota_abstractions.request_information import RequestInformation
from kiota_abstractions.request_option import RequestOption
from kiota_abstractions.serialization import Parsable, ParsableFactory
from typing import Any, Optional, TYPE_CHECKING, Union
from warnings import warn

if TYPE_CHECKING:
    from ..models.audit_action import AuditAction
    from ..models.audit_actor_kind import AuditActorKind
    from ..models.audit_entry_page import AuditEntryPage
    from ..models.problem_details import ProblemDetails

class AuditEntriesRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /audit-entries
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new AuditEntriesRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/audit-entries{?action,actorId,actorKind,from,ip,page,pageSize,requestId,targetId,targetType,to}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[AuditEntriesRequestBuilderGetQueryParameters]] = None) -> Optional[AuditEntryPage]:
        """
        List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope)
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[AuditEntryPage]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.audit_entry_page import AuditEntryPage

        return await self.request_adapter.send_async(request_info, AuditEntryPage, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[AuditEntriesRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope)
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> AuditEntriesRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: AuditEntriesRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return AuditEntriesRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class AuditEntriesRequestBuilderGetQueryParameters():
        """
        List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope)
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "actor_id":
                return "actorId"
            if original_name == "actor_kind":
                return "actorKind"
            if original_name == "from_":
                return "from"
            if original_name == "page_size":
                return "pageSize"
            if original_name == "request_id":
                return "requestId"
            if original_name == "target_id":
                return "targetId"
            if original_name == "target_type":
                return "targetType"
            if original_name == "action":
                return "action"
            if original_name == "ip":
                return "ip"
            if original_name == "page":
                return "page"
            if original_name == "to":
                return "to"
            return original_name
        
        # Only entries with exactly this action
        action: Optional[AuditAction] = None

        # Only entries by the actor with this id (a User id or an API token id); ignored for the staff member kind
        actor_id: Optional[str] = None

        # Only entries by this kind of actor
        actor_kind: Optional[AuditActorKind] = None

        # Only entries at or after this time
        from_: Optional[datetime.datetime] = None

        # Only entries from this client address
        ip: Optional[str] = None

        # The number of the page, from 1: 1 when absent. A page past the last one is empty
        page: Optional[int] = None

        # Most items on the page: 25 when absent, at most 100; a larger size is refused
        page_size: Optional[int] = None

        # Only entries made under this request id
        request_id: Optional[str] = None

        # Only entries about the target with this id
        target_id: Optional[str] = None

        # Only entries about this target type, e.g. integration
        target_type: Optional[str] = None

        # Only entries strictly before this time
        to: Optional[datetime.datetime] = None

    
    @dataclass
    class AuditEntriesRequestBuilderGetRequestConfiguration(RequestConfiguration[AuditEntriesRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

