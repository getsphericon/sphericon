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
    from ..models.create_sms_broadcast_input import CreateSmsBroadcastInput
    from ..models.problem_details import ProblemDetails
    from ..models.sms_broadcast_resource import SmsBroadcastResource
    from .item.with_broadcast_item_request_builder import WithBroadcastItemRequestBuilder

class SmsBroadcastsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /sms-broadcasts
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new SmsBroadcastsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/sms-broadcasts", path_parameters)
    
    def by_broadcast_id(self,broadcast_id: str) -> WithBroadcastItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.smsBroadcasts.item collection
        param broadcast_id: Unique identifier
        Returns: WithBroadcastItemRequestBuilder
        """
        if broadcast_id is None:
            raise TypeError("broadcast_id cannot be null.")
        from .item.with_broadcast_item_request_builder import WithBroadcastItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["broadcastId"] = broadcast_id
        return WithBroadcastItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def post(self,body: CreateSmsBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[SmsBroadcastResource]:
        """
        Create a draft SMS broadcast
        param body: Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SmsBroadcastResource]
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
        from ..models.sms_broadcast_resource import SmsBroadcastResource

        return await self.request_adapter.send_async(request_info, SmsBroadcastResource, error_mapping)
    
    def to_post_request_information(self,body: CreateSmsBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Create a draft SMS broadcast
        param body: Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 400.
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
    
    def with_url(self,raw_url: str) -> SmsBroadcastsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: SmsBroadcastsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return SmsBroadcastsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class SmsBroadcastsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

