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
    from ...models.problem_details import ProblemDetails

class WithVisitorItemRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /visitors/{visitorId}
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WithVisitorItemRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/visitors/{visitorId}{?visitorNamespace}", path_parameters)
    
    async def delete(self,request_configuration: Optional[RequestConfiguration[WithVisitorItemRequestBuilderDeleteQueryParameters]] = None) -> None:
        """
        Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or acustomer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: None
        """
        request_info = self.to_delete_request_information(
            request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        return await self.request_adapter.send_no_response_content_async(request_info, error_mapping)
    
    def to_delete_request_information(self,request_configuration: Optional[RequestConfiguration[WithVisitorItemRequestBuilderDeleteQueryParameters]] = None) -> RequestInformation:
        """
        Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or acustomer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.DELETE, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/problem+json")
        return request_info
    
    def with_url(self,raw_url: str) -> WithVisitorItemRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: WithVisitorItemRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return WithVisitorItemRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class WithVisitorItemRequestBuilderDeleteQueryParameters():
        """
        Erase an anonymous visitor and its events (GDPR Art. 17), named by the id the tracker or acustomer data platform gave it. It needs no contact and succeeds also when nothing is found. Requires the contacts:erase scope.
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "visitor_namespace":
                return "visitorNamespace"
            return original_name
        
        # Whose id `visitorId` is: the tracker's (the default) or a customer data platform's. The same text in two namespaces is two visitors; a platform with no Event source in the Workspace names nothing
        visitor_namespace: Optional[str] = None

    
    @dataclass
    class WithVisitorItemRequestBuilderDeleteRequestConfiguration(RequestConfiguration[WithVisitorItemRequestBuilderDeleteQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

