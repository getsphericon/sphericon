from __future__ import annotations
from collections.abc import Callable
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.request_adapter import RequestAdapter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .item.with_visitor_item_request_builder import WithVisitorItemRequestBuilder

class VisitorsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /visitors
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new VisitorsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/visitors", path_parameters)
    
    def by_visitor_id(self,visitor_id: str) -> WithVisitorItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.visitors.item collection
        param visitor_id: The anonymous visitor id
        Returns: WithVisitorItemRequestBuilder
        """
        if visitor_id is None:
            raise TypeError("visitor_id cannot be null.")
        from .item.with_visitor_item_request_builder import WithVisitorItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["visitorId"] = visitor_id
        return WithVisitorItemRequestBuilder(self.request_adapter, url_tpl_params)
    

