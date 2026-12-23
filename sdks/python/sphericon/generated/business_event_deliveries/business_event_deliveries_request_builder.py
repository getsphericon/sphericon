from __future__ import annotations
from collections.abc import Callable
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.request_adapter import RequestAdapter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .item.with_business_event_delivery_item_request_builder import WithBusinessEventDeliveryItemRequestBuilder

class BusinessEventDeliveriesRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /business-event-deliveries
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new BusinessEventDeliveriesRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/business-event-deliveries", path_parameters)
    
    def by_business_event_delivery_id(self,business_event_delivery_id: str) -> WithBusinessEventDeliveryItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.businessEventDeliveries.item collection
        param business_event_delivery_id: Unique identifier
        Returns: WithBusinessEventDeliveryItemRequestBuilder
        """
        if business_event_delivery_id is None:
            raise TypeError("business_event_delivery_id cannot be null.")
        from .item.with_business_event_delivery_item_request_builder import WithBusinessEventDeliveryItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["businessEventDeliveryId"] = business_event_delivery_id
        return WithBusinessEventDeliveryItemRequestBuilder(self.request_adapter, url_tpl_params)
    

