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
    from ..models.create_unsubscribe_input import CreateUnsubscribeInput
    from ..models.problem_details import ProblemDetails
    from ..models.unsubscribe_page import UnsubscribePage
    from ..models.unsubscribe_resource import UnsubscribeResource
    from .item.with_unsubscribe_item_request_builder import WithUnsubscribeItemRequestBuilder

class UnsubscribesRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /unsubscribes
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new UnsubscribesRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/unsubscribes{?page,pageSize}", path_parameters)
    
    def by_unsubscribe_id(self,unsubscribe_id: str) -> WithUnsubscribeItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.unsubscribes.item collection
        param unsubscribe_id: Unique identifier
        Returns: WithUnsubscribeItemRequestBuilder
        """
        if unsubscribe_id is None:
            raise TypeError("unsubscribe_id cannot be null.")
        from .item.with_unsubscribe_item_request_builder import WithUnsubscribeItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["unsubscribeId"] = unsubscribe_id
        return WithUnsubscribeItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[UnsubscribesRequestBuilderGetQueryParameters]] = None) -> Optional[UnsubscribePage]:
        """
        List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[UnsubscribePage]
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
        from ..models.unsubscribe_page import UnsubscribePage

        return await self.request_adapter.send_async(request_info, UnsubscribePage, error_mapping)
    
    async def post(self,body: CreateUnsubscribeInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[UnsubscribeResource]:
        """
        Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribe-lifts` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
        param body: Request body for recording an unsubscribe
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[UnsubscribeResource]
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
        from ..models.unsubscribe_resource import UnsubscribeResource

        return await self.request_adapter.send_async(request_info, UnsubscribeResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[UnsubscribesRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: CreateUnsubscribeInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Record that a destination unsubscribed from a sending source, for an opt-out that reached youby any route. On `email` the request names the `sendingSource` the person left: `broadcasts`,an Automation, a Topic, or `everything`. On `telegram` and `sms` it is `everything`and may be left out. Idempotent. An opt-out recorded by anAPI token has the `via` `api`, which `POST /unsubscribe-lifts` can lift; one an Agent connectionrecords is `manual`. A later opt-out by any other route replaces the `via` of a standing `api`one and counts no second unsubscribe. Lifting a Suppression is not available through the API.
        param body: Request body for recording an unsubscribe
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
    
    def with_url(self,raw_url: str) -> UnsubscribesRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: UnsubscribesRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return UnsubscribesRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class UnsubscribesRequestBuilderGetQueryParameters():
        """
        List the Unsubscribes that stand, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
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
    class UnsubscribesRequestBuilderGetRequestConfiguration(RequestConfiguration[UnsubscribesRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class UnsubscribesRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

