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
    from ....models.sms_broadcast_resource import SmsBroadcastResource
    from ....models.update_sms_broadcast_input import UpdateSmsBroadcastInput
    from .test_send.test_send_request_builder import TestSendRequestBuilder

class SmsItemRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /broadcasts/sms/{id}
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new SmsItemRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/broadcasts/sms/{id}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[SmsBroadcastResource]:
        """
        Read an SMS broadcast
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SmsBroadcastResource]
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
        from ....models.sms_broadcast_resource import SmsBroadcastResource

        return await self.request_adapter.send_async(request_info, SmsBroadcastResource, error_mapping)
    
    async def put(self,body: UpdateSmsBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[SmsBroadcastResource]:
        """
        Update a draft SMS broadcast. An archived broadcast is a 409, and so is one past draft.
        param body: Request body for updating a draft SMS broadcast: an omitted field keeps its value, null clears it
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SmsBroadcastResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_put_request_information(
            body, request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.sms_broadcast_resource import SmsBroadcastResource

        return await self.request_adapter.send_async(request_info, SmsBroadcastResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read an SMS broadcast
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_put_request_information(self,body: UpdateSmsBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Update a draft SMS broadcast. An archived broadcast is a 409, and so is one past draft.
        param body: Request body for updating a draft SMS broadcast: an omitted field keeps its value, null clears it
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = RequestInformation(Method.PUT, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        request_info.set_content_from_parsable(self.request_adapter, "application/json", body)
        return request_info
    
    def with_url(self,raw_url: str) -> SmsItemRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: SmsItemRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return SmsItemRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def test_send(self) -> TestSendRequestBuilder:
        """
        The testSend property
        """
        from .test_send.test_send_request_builder import TestSendRequestBuilder

        return TestSendRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class SmsItemRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class SmsItemRequestBuilderPutRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

