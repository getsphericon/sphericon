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
    from ...models.control_group_report import ControlGroupReport
    from ...models.problem_details import ProblemDetails

class ControlGroupReportRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /workspace/control-group-report
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new ControlGroupReportRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/workspace/control-group-report", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ControlGroupReport]:
        """
        Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest's minus the Control group's) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ControlGroupReport]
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
        from ...models.control_group_report import ControlGroupReport

        return await self.request_adapter.send_async(request_info, ControlGroupReport, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read the Control group report (ADR 0163): per period, the Contacts held back from everymarketing message and the rest, their net revenue per Contact, the share of them that orderedand their Orders per Contact, with each difference (the rest's minus the Control group's) andits 95% confidence interval. Use it, not credited revenue, to tell what the marketing adds: acredited Order may have come anyway. Empty while the Control group was never on; only a personturns it on, resets it or changes its share, in the console.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> ControlGroupReportRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: ControlGroupReportRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return ControlGroupReportRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class ControlGroupReportRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

