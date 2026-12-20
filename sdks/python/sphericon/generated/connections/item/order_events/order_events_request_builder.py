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
    from ....models.store_order_event_history import StoreOrderEventHistory
    from .item.with_order_event_item_request_builder import WithOrderEventItemRequestBuilder

class OrderEventsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /connections/{connectionId}/order-events
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new OrderEventsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/connections/{connectionId}/order-events{?before}", path_parameters)
    
    def by_order_event_id(self,order_event_id: str) -> WithOrderEventItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.connections.item.orderEvents.item collection
        param order_event_id: The failed order delivery ID.
        Returns: WithOrderEventItemRequestBuilder
        """
        if order_event_id is None:
            raise TypeError("order_event_id cannot be null.")
        from .item.with_order_event_item_request_builder import WithOrderEventItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["orderEventId"] = order_event_id
        return WithOrderEventItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[OrderEventsRequestBuilderGetQueryParameters]] = None) -> Optional[StoreOrderEventHistory]:
        """
        Read a page of verified order deliveries for this Connection, newest first.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[StoreOrderEventHistory]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.store_order_event_history import StoreOrderEventHistory

        return await self.request_adapter.send_async(request_info, StoreOrderEventHistory, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[OrderEventsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        Read a page of verified order deliveries for this Connection, newest first.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> OrderEventsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: OrderEventsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return OrderEventsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class OrderEventsRequestBuilderGetQueryParameters():
        """
        Read a page of verified order deliveries for this Connection, newest first.
        """
        # The cursor from the previous page, omitted for the first page.
        before: Optional[str] = None

    
    @dataclass
    class OrderEventsRequestBuilderGetRequestConfiguration(RequestConfiguration[OrderEventsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

