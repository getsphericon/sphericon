from __future__ import annotations
from collections.abc import Callable
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.request_adapter import RequestAdapter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .item.with_store_order_delivery_item_request_builder import WithStoreOrderDeliveryItemRequestBuilder

class StoreOrderDeliveriesRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /store-order-deliveries
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new StoreOrderDeliveriesRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/store-order-deliveries", path_parameters)
    
    def by_store_order_delivery_id(self,store_order_delivery_id: str) -> WithStoreOrderDeliveryItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.storeOrderDeliveries.item collection
        param store_order_delivery_id: Unique identifier
        Returns: WithStoreOrderDeliveryItemRequestBuilder
        """
        if store_order_delivery_id is None:
            raise TypeError("store_order_delivery_id cannot be null.")
        from .item.with_store_order_delivery_item_request_builder import WithStoreOrderDeliveryItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["storeOrderDeliveryId"] = store_order_delivery_id
        return WithStoreOrderDeliveryItemRequestBuilder(self.request_adapter, url_tpl_params)
    

