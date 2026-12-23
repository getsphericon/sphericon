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
    from ..models.automation_page import AutomationPage
    from ..models.automation_resource import AutomationResource
    from ..models.create_automation_input import CreateAutomationInput
    from ..models.problem_details import ProblemDetails
    from .item.with_automation_item_request_builder import WithAutomationItemRequestBuilder

class AutomationsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /automations
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new AutomationsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/automations{?archived,page,pageSize}", path_parameters)
    
    def by_automation_id(self,automation_id: str) -> WithAutomationItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.automations.item collection
        param automation_id: Unique identifier
        Returns: WithAutomationItemRequestBuilder
        """
        if automation_id is None:
            raise TypeError("automation_id cannot be null.")
        from .item.with_automation_item_request_builder import WithAutomationItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["automationId"] = automation_id
        return WithAutomationItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[AutomationsRequestBuilderGetQueryParameters]] = None) -> Optional[AutomationPage]:
        """
        List Automations, a page at a time, each without its versions, which the get answers
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[AutomationPage]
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
        from ..models.automation_page import AutomationPage

        return await self.request_adapter.send_async(request_info, AutomationPage, error_mapping)
    
    async def post(self,body: CreateAutomationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[AutomationResource]:
        """
        Create an Automation
        param body: Request body for creating an automation (always created inactive)
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[AutomationResource]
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
        from ..models.automation_resource import AutomationResource

        return await self.request_adapter.send_async(request_info, AutomationResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[AutomationsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List Automations, a page at a time, each without its versions, which the get answers
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: CreateAutomationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Create an Automation
        param body: Request body for creating an automation (always created inactive)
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
    
    def with_url(self,raw_url: str) -> AutomationsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: AutomationsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return AutomationsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class AutomationsRequestBuilderGetQueryParameters():
        """
        List Automations, a page at a time, each without its versions, which the get answers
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
            if original_name == "archived":
                return "archived"
            if original_name == "page":
                return "page"
            return original_name
        
        # true lists the archived automations instead of the kept ones; the default hides them
        archived: Optional[bool] = None

        # The number of the page, from 1: 1 when absent. A page past the last one is empty
        page: Optional[int] = None

        # Most items on the page: 25 when absent, at most 100; a larger size is refused
        page_size: Optional[int] = None

    
    @dataclass
    class AutomationsRequestBuilderGetRequestConfiguration(RequestConfiguration[AutomationsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class AutomationsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

