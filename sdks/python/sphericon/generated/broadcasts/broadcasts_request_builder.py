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
    from ..models.broadcast_channel import BroadcastChannel
    from ..models.problem_details import ProblemDetails
    from .broadcasts_get_response import BroadcastsGetResponse
    from .email.email_request_builder import EmailRequestBuilder
    from .item.broadcasts_item_request_builder import BroadcastsItemRequestBuilder
    from .sms.sms_request_builder import SmsRequestBuilder
    from .telegram.telegram_request_builder import TelegramRequestBuilder

class BroadcastsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /broadcasts
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new BroadcastsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/broadcasts{?archived,channel,page,pageSize}", path_parameters)
    
    def by_id(self,id: str) -> BroadcastsItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.broadcasts.item collection
        param id: Unique identifier
        Returns: BroadcastsItemRequestBuilder
        """
        if id is None:
            raise TypeError("id cannot be null.")
        from .item.broadcasts_item_request_builder import BroadcastsItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["id"] = id
        return BroadcastsItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[BroadcastsRequestBuilderGetQueryParameters]] = None) -> Optional[BroadcastsGetResponse]:
        """
        List the broadcasts of every Channel, each as its summary
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[BroadcastsGetResponse]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from .broadcasts_get_response import BroadcastsGetResponse

        return await self.request_adapter.send_async(request_info, BroadcastsGetResponse, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[BroadcastsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List the broadcasts of every Channel, each as its summary
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> BroadcastsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: BroadcastsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return BroadcastsRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def email(self) -> EmailRequestBuilder:
        """
        The email property
        """
        from .email.email_request_builder import EmailRequestBuilder

        return EmailRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def sms(self) -> SmsRequestBuilder:
        """
        The sms property
        """
        from .sms.sms_request_builder import SmsRequestBuilder

        return SmsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def telegram(self) -> TelegramRequestBuilder:
        """
        The telegram property
        """
        from .telegram.telegram_request_builder import TelegramRequestBuilder

        return TelegramRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class BroadcastsRequestBuilderGetQueryParameters():
        """
        List the broadcasts of every Channel, each as its summary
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
            if original_name == "channel":
                return "channel"
            if original_name == "page":
                return "page"
            return original_name
        
        # true lists the archived broadcasts instead of the kept ones; the default hides them
        archived: Optional[bool] = None

        # Only the broadcasts on this Channel; every Channel when absent
        channel: Optional[BroadcastChannel] = None

        # Page number (1-based)
        page: Optional[int] = None

        # Page size
        page_size: Optional[int] = None

    
    @dataclass
    class BroadcastsRequestBuilderGetRequestConfiguration(RequestConfiguration[BroadcastsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

