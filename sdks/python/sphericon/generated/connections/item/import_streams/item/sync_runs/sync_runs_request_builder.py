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
    from ......models.problem_details import ProblemDetails
    from ......models.sync_run_page import SyncRunPage

class SyncRunsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /connections/{connectionId}/import-streams/{streamId}/sync-runs
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new SyncRunsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/connections/{connectionId}/import-streams/{streamId}/sync-runs{?page,pageSize}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[SyncRunsRequestBuilderGetQueryParameters]] = None) -> Optional[SyncRunPage]:
        """
        List the Sync runs of a stream, newest first: its imports and its reconciliations (ADR 0350). A run is removed 30 days after it finished. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SyncRunPage]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ......models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ......models.sync_run_page import SyncRunPage

        return await self.request_adapter.send_async(request_info, SyncRunPage, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[SyncRunsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List the Sync runs of a stream, newest first: its imports and its reconciliations (ADR 0350). A run is removed 30 days after it finished. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> SyncRunsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: SyncRunsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return SyncRunsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class SyncRunsRequestBuilderGetQueryParameters():
        """
        List the Sync runs of a stream, newest first: its imports and its reconciliations (ADR 0350). A run is removed 30 days after it finished. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "page_size":
                return "pageSize"
            if original_name == "page":
                return "page"
            return original_name
        
        # The number of the page, from 1: 1 when absent. A page past the last one is empty
        page: Optional[int] = None

        # Most items on the page: 25 when absent, at most 100; a larger size is refused
        page_size: Optional[int] = None

    
    @dataclass
    class SyncRunsRequestBuilderGetRequestConfiguration(RequestConfiguration[SyncRunsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

