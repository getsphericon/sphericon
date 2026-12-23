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
    from ...models.automation_resource import AutomationResource
    from ...models.problem_details import ProblemDetails
    from ...models.update_automation_input import UpdateAutomationInput
    from .archive.archive_request_builder import ArchiveRequestBuilder
    from .deactivate.deactivate_request_builder import DeactivateRequestBuilder
    from .enrollments.enrollments_request_builder import EnrollmentsRequestBuilder
    from .path_preview.path_preview_request_builder import PathPreviewRequestBuilder
    from .publish.publish_request_builder import PublishRequestBuilder
    from .report.report_request_builder import ReportRequestBuilder
    from .revert.revert_request_builder import RevertRequestBuilder
    from .review.review_request_builder import ReviewRequestBuilder
    from .skipped_entries.skipped_entries_request_builder import SkippedEntriesRequestBuilder
    from .unarchive.unarchive_request_builder import UnarchiveRequestBuilder

class WithAutomationItemRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /automations/{automationId}
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WithAutomationItemRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/automations/{automationId}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[AutomationResource]:
        """
        Read an Automation by its id. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[AutomationResource]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ...models.automation_resource import AutomationResource

        return await self.request_adapter.send_async(request_info, AutomationResource, error_mapping)
    
    async def patch(self,body: UpdateAutomationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[AutomationResource]:
        """
        Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
        param body: Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[AutomationResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_patch_request_information(
            body, request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "412": ProblemDetails,
            "428": ProblemDetails,
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ...models.automation_resource import AutomationResource

        return await self.request_adapter.send_async(request_info, AutomationResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read an Automation by its id. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_patch_request_information(self,body: UpdateAutomationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
        param body: Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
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
    
    def with_url(self,raw_url: str) -> WithAutomationItemRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: WithAutomationItemRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return WithAutomationItemRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def archive(self) -> ArchiveRequestBuilder:
        """
        The archive property
        """
        from .archive.archive_request_builder import ArchiveRequestBuilder

        return ArchiveRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def deactivate(self) -> DeactivateRequestBuilder:
        """
        The deactivate property
        """
        from .deactivate.deactivate_request_builder import DeactivateRequestBuilder

        return DeactivateRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def enrollments(self) -> EnrollmentsRequestBuilder:
        """
        The enrollments property
        """
        from .enrollments.enrollments_request_builder import EnrollmentsRequestBuilder

        return EnrollmentsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def path_preview(self) -> PathPreviewRequestBuilder:
        """
        The pathPreview property
        """
        from .path_preview.path_preview_request_builder import PathPreviewRequestBuilder

        return PathPreviewRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def publish(self) -> PublishRequestBuilder:
        """
        The publish property
        """
        from .publish.publish_request_builder import PublishRequestBuilder

        return PublishRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def report(self) -> ReportRequestBuilder:
        """
        The report property
        """
        from .report.report_request_builder import ReportRequestBuilder

        return ReportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def revert(self) -> RevertRequestBuilder:
        """
        The revert property
        """
        from .revert.revert_request_builder import RevertRequestBuilder

        return RevertRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def review(self) -> ReviewRequestBuilder:
        """
        The review property
        """
        from .review.review_request_builder import ReviewRequestBuilder

        return ReviewRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def skipped_entries(self) -> SkippedEntriesRequestBuilder:
        """
        The skippedEntries property
        """
        from .skipped_entries.skipped_entries_request_builder import SkippedEntriesRequestBuilder

        return SkippedEntriesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def unarchive(self) -> UnarchiveRequestBuilder:
        """
        The unarchive property
        """
        from .unarchive.unarchive_request_builder import UnarchiveRequestBuilder

        return UnarchiveRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class WithAutomationItemRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithAutomationItemRequestBuilderPatchRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

