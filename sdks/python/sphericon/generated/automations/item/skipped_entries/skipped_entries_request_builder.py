from __future__ import annotations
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
    from ....models.problem_details import ProblemDetails
    from ....models.skipped_entry_list import SkippedEntryList

class SkippedEntriesRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /automations/{automationId}/skipped-entries
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new SkippedEntriesRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/automations/{automationId}/skipped-entries{?contactId,cursor,limit}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[SkippedEntriesRequestBuilderGetQueryParameters]] = None) -> Optional[SkippedEntryList]:
        """
        List an automation's skipped entries, newest first: the entries its entry checks refused, eachwith its reason. Needs the automations:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SkippedEntryList]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.skipped_entry_list import SkippedEntryList

        return await self.request_adapter.send_async(request_info, SkippedEntryList, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[SkippedEntriesRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List an automation's skipped entries, newest first: the entries its entry checks refused, eachwith its reason. Needs the automations:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> SkippedEntriesRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: SkippedEntriesRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return SkippedEntriesRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class SkippedEntriesRequestBuilderGetQueryParameters():
        """
        List an automation's skipped entries, newest first: the entries its entry checks refused, eachwith its reason. Needs the automations:read scope.
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "contact_id":
                return "contactId"
            if original_name == "cursor":
                return "cursor"
            if original_name == "limit":
                return "limit"
            return original_name
        
        # Only the skipped entries of this contact
        contact_id: Optional[str] = None

        # The `nextCursor` of the page before, opaque; absent for the first page
        cursor: Optional[str] = None

        # Most items on the page: 25 when absent, at most 100; a larger limit is refused
        limit: Optional[int] = None

    
    @dataclass
    class SkippedEntriesRequestBuilderGetRequestConfiguration(RequestConfiguration[SkippedEntriesRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

