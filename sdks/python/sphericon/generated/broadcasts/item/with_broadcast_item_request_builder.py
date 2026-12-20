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
    from ...models.problem_details import ProblemDetails
    from .archive.archive_request_builder import ArchiveRequestBuilder
    from .broadcast_resource import BroadcastResource
    from .cancel.cancel_request_builder import CancelRequestBuilder
    from .report.report_request_builder import ReportRequestBuilder
    from .review.review_request_builder import ReviewRequestBuilder
    from .schedule.schedule_request_builder import ScheduleRequestBuilder
    from .segment.segment_request_builder import SegmentRequestBuilder
    from .test_send.test_send_request_builder import TestSendRequestBuilder
    from .unarchive.unarchive_request_builder import UnarchiveRequestBuilder
    from .unschedule.unschedule_request_builder import UnscheduleRequestBuilder
    from .update_broadcast_input import UpdateBroadcastInput

class WithBroadcastItemRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /broadcasts/{broadcastId}
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WithBroadcastItemRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/broadcasts/{broadcastId}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[BroadcastResource]:
        """
        Read a broadcast of any Channel, with its content in its Channel's shape. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[BroadcastResource]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from .broadcast_resource import BroadcastResource

        return await self.request_adapter.send_async(request_info, BroadcastResource, error_mapping)
    
    async def patch(self,body: UpdateBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[BroadcastResource]:
        """
        Update a draft broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. The body names the broadcast's `channel`, which cannot change (400). Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision
        param body: Request body for updating a draft broadcast, a JSON Merge Patch (ADR 0222) by the broadcast's `channel`: a field it leaves out keeps its value and `null` clears it
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[BroadcastResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_patch_request_information(
            body, request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from .broadcast_resource import BroadcastResource

        return await self.request_adapter.send_async(request_info, BroadcastResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read a broadcast of any Channel, with its content in its Channel's shape. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_patch_request_information(self,body: UpdateBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Update a draft broadcast by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. The body names the broadcast's `channel`, which cannot change (400). Requires `If-Match`. An archived broadcast is a 409, and so is one past draft. The answer's `ETag` is the new Revision
        param body: Request body for updating a draft broadcast, a JSON Merge Patch (ADR 0222) by the broadcast's `channel`: a field it leaves out keeps its value and `null` clears it
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = RequestInformation(Method.PATCH, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        request_info.set_content_from_parsable(self.request_adapter, "application/merge-patch+json", body)
        return request_info
    
    def with_url(self,raw_url: str) -> WithBroadcastItemRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: WithBroadcastItemRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return WithBroadcastItemRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def archive(self) -> ArchiveRequestBuilder:
        """
        The archive property
        """
        from .archive.archive_request_builder import ArchiveRequestBuilder

        return ArchiveRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def cancel(self) -> CancelRequestBuilder:
        """
        The cancel property
        """
        from .cancel.cancel_request_builder import CancelRequestBuilder

        return CancelRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def report(self) -> ReportRequestBuilder:
        """
        The report property
        """
        from .report.report_request_builder import ReportRequestBuilder

        return ReportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def review(self) -> ReviewRequestBuilder:
        """
        The review property
        """
        from .review.review_request_builder import ReviewRequestBuilder

        return ReviewRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def schedule(self) -> ScheduleRequestBuilder:
        """
        The schedule property
        """
        from .schedule.schedule_request_builder import ScheduleRequestBuilder

        return ScheduleRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def segment(self) -> SegmentRequestBuilder:
        """
        The segment property
        """
        from .segment.segment_request_builder import SegmentRequestBuilder

        return SegmentRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def test_send(self) -> TestSendRequestBuilder:
        """
        The testSend property
        """
        from .test_send.test_send_request_builder import TestSendRequestBuilder

        return TestSendRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def unarchive(self) -> UnarchiveRequestBuilder:
        """
        The unarchive property
        """
        from .unarchive.unarchive_request_builder import UnarchiveRequestBuilder

        return UnarchiveRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def unschedule(self) -> UnscheduleRequestBuilder:
        """
        The unschedule property
        """
        from .unschedule.unschedule_request_builder import UnscheduleRequestBuilder

        return UnscheduleRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class WithBroadcastItemRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithBroadcastItemRequestBuilderPatchRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

