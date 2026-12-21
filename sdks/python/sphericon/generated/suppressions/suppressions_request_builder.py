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
    from ..models.create_suppression_input import CreateSuppressionInput
    from ..models.problem_details import ProblemDetails
    from ..models.suppression_page import SuppressionPage
    from ..models.suppression_resource import SuppressionResource
    from .item.with_suppression_item_request_builder import WithSuppressionItemRequestBuilder

class SuppressionsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /suppressions
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new SuppressionsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/suppressions{?page,pageSize}", path_parameters)
    
    def by_suppression_id(self,suppression_id: str) -> WithSuppressionItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.suppressions.item collection
        param suppression_id: Unique identifier
        Returns: WithSuppressionItemRequestBuilder
        """
        if suppression_id is None:
            raise TypeError("suppression_id cannot be null.")
        from .item.with_suppression_item_request_builder import WithSuppressionItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["suppressionId"] = suppression_id
        return WithSuppressionItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[SuppressionsRequestBuilderGetQueryParameters]] = None) -> Optional[SuppressionPage]:
        """
        List the Suppressions that stand, a page at a time. A lifted one is not listed. The list has no address filter: an address is looked up with `POST /destination-lookups`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SuppressionPage]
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
        from ..models.suppression_page import SuppressionPage

        return await self.request_adapter.send_async(request_info, SuppressionPage, error_mapping)
    
    async def post(self,body: CreateSuppressionInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[SuppressionResource]:
        """
        Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
        param body: Request body for suppressing a destination
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SuppressionResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_post_request_information(
            body, request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.suppression_resource import SuppressionResource

        return await self.request_adapter.send_async(request_info, SuppressionResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[SuppressionsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List the Suppressions that stand, a page at a time. A lifted one is not listed. The list has no address filter: an address is looked up with `POST /destination-lookups`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: CreateSuppressionInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Suppress a destination so no surface sends to it (a manual Suppression).Idempotent: an already-suppressed destination keeps its existing entry andreason. Lifting a suppression is not available through the API.
        param body: Request body for suppressing a destination
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = RequestInformation(Method.POST, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        request_info.set_content_from_parsable(self.request_adapter, "application/json", body)
        return request_info
    
    def with_url(self,raw_url: str) -> SuppressionsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: SuppressionsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return SuppressionsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class SuppressionsRequestBuilderGetQueryParameters():
        """
        List the Suppressions that stand, a page at a time. A lifted one is not listed. The list has no address filter: an address is looked up with `POST /destination-lookups`.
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
    class SuppressionsRequestBuilderGetRequestConfiguration(RequestConfiguration[SuppressionsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class SuppressionsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

