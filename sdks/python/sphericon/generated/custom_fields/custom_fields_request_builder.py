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
    from ..models.custom_field_page import CustomFieldPage
    from ..models.problem_details import ProblemDetails
    from .item.with_custom_field_item_request_builder import WithCustomFieldItemRequestBuilder

class CustomFieldsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /custom-fields
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new CustomFieldsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/custom-fields{?page,pageSize}", path_parameters)
    
    def by_custom_field_id(self,custom_field_id: str) -> WithCustomFieldItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.customFields.item collection
        param custom_field_id: Unique identifier
        Returns: WithCustomFieldItemRequestBuilder
        """
        if custom_field_id is None:
            raise TypeError("custom_field_id cannot be null.")
        from .item.with_custom_field_item_request_builder import WithCustomFieldItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["customFieldId"] = custom_field_id
        return WithCustomFieldItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[CustomFieldsRequestBuilderGetQueryParameters]] = None) -> Optional[CustomFieldPage]:
        """
        List the workspace's custom field definitions, ascending by id, a page at a time
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[CustomFieldPage]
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
        from ..models.custom_field_page import CustomFieldPage

        return await self.request_adapter.send_async(request_info, CustomFieldPage, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[CustomFieldsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List the workspace's custom field definitions, ascending by id, a page at a time
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> CustomFieldsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: CustomFieldsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return CustomFieldsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class CustomFieldsRequestBuilderGetQueryParameters():
        """
        List the workspace's custom field definitions, ascending by id, a page at a time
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
    class CustomFieldsRequestBuilderGetRequestConfiguration(RequestConfiguration[CustomFieldsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

