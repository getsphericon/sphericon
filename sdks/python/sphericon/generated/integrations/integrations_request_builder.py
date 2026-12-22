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
    from ..models.create_integration_input import CreateIntegrationInput
    from ..models.integration_page import IntegrationPage
    from ..models.integration_resource import IntegrationResource
    from ..models.problem_details import ProblemDetails
    from .item.with_integration_item_request_builder import WithIntegrationItemRequestBuilder

class IntegrationsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /integrations
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new IntegrationsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/integrations{?page,pageSize}", path_parameters)
    
    def by_integration_id(self,integration_id: str) -> WithIntegrationItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.integrations.item collection
        param integration_id: Unique identifier
        Returns: WithIntegrationItemRequestBuilder
        """
        if integration_id is None:
            raise TypeError("integration_id cannot be null.")
        from .item.with_integration_item_request_builder import WithIntegrationItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["integrationId"] = integration_id
        return WithIntegrationItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[IntegrationsRequestBuilderGetQueryParameters]] = None) -> Optional[IntegrationPage]:
        """
        List integrations, a page at a time
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[IntegrationPage]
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
        from ..models.integration_page import IntegrationPage

        return await self.request_adapter.send_async(request_info, IntegrationPage, error_mapping)
    
    async def post(self,body: CreateIntegrationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[IntegrationResource]:
        """
        Create an integration
        param body: Create a Sending integration. Authorize the Provider in a Connection first when the senderconfiguration takes a `connectionId`. The configuration kind determines the Channel and Provider.A Built-in provider's sender, such as the Test inbox, is a `generic` config with no `connectionId`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[IntegrationResource]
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
        from ..models.integration_resource import IntegrationResource

        return await self.request_adapter.send_async(request_info, IntegrationResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[IntegrationsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List integrations, a page at a time
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: CreateIntegrationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Create an integration
        param body: Create a Sending integration. Authorize the Provider in a Connection first when the senderconfiguration takes a `connectionId`. The configuration kind determines the Channel and Provider.A Built-in provider's sender, such as the Test inbox, is a `generic` config with no `connectionId`.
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
    
    def with_url(self,raw_url: str) -> IntegrationsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: IntegrationsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return IntegrationsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class IntegrationsRequestBuilderGetQueryParameters():
        """
        List integrations, a page at a time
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
    class IntegrationsRequestBuilderGetRequestConfiguration(RequestConfiguration[IntegrationsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class IntegrationsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

