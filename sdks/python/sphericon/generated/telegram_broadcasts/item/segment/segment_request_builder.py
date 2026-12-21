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
    from ....models.broadcast_summary import BroadcastSummary
    from ....models.problem_details import ProblemDetails
    from ....models.set_broadcast_segment_input import SetBroadcastSegmentInput

class SegmentRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/segment
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new SegmentRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/segment", path_parameters)
    
    async def delete(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> None:
        """
        Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: None
        """
        request_info = self.to_delete_request_information(
            request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "412": ProblemDetails,
            "428": ProblemDetails,
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        return await self.request_adapter.send_no_response_content_async(request_info, error_mapping)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[BroadcastSummary]:
        """
        Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[BroadcastSummary]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.broadcast_summary import BroadcastSummary

        return await self.request_adapter.send_async(request_info, BroadcastSummary, error_mapping)
    
    async def put(self,body: SetBroadcastSegmentInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[BroadcastSummary]:
        """
        Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409.
        param body: Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[BroadcastSummary]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_put_request_information(
            body, request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "412": ProblemDetails,
            "428": ProblemDetails,
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.broadcast_summary import BroadcastSummary

        return await self.request_adapter.send_async(request_info, BroadcastSummary, error_mapping)
    
    def to_delete_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Clear the Segment of a draft broadcast, which leaves its audience to be chosen again: Send and Schedule refuse it with 400 until a Segment is set. Requires `If-Match`. Clearing a cleared Segment changes nothing. An archived broadcast is a 409.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.DELETE, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/problem+json")
        return request_info
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read the Segment the broadcast goes to: the broadcast's summary, whose `segment` is null while its audience is not chosen. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_put_request_information(self,body: SetBroadcastSegmentInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Set the Segment of a draft broadcast, which chooses its audience. Does not send. Requires `If-Match`. An archived broadcast is a 409.
        param body: Request body for setting a broadcast's Segment. The broadcast's Revision is the request's `If-Match`.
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
    
    def with_url(self,raw_url: str) -> SegmentRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: SegmentRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return SegmentRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class SegmentRequestBuilderDeleteRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class SegmentRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class SegmentRequestBuilderPutRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

