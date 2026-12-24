from __future__ import annotations
import datetime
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
    from ....models.automation_report import AutomationReport
    from ....models.problem_details import ProblemDetails

class ReportRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /automations/{automationId}/report
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new ReportRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/automations/{automationId}/report{?from,to,version}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[ReportRequestBuilderGetQueryParameters]] = None) -> Optional[AutomationReport]:
        """
        Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[AutomationReport]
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
        from ....models.automation_report import AutomationReport

        return await self.request_adapter.send_async(request_info, AutomationReport, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[ReportRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> ReportRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: ReportRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return ReportRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class ReportRequestBuilderGetQueryParameters():
        """
        Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "from_":
                return "from"
            if original_name == "to":
                return "to"
            if original_name == "version":
                return "version"
            return original_name
        
        # The first Report day of the results, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
        from_: Optional[datetime.date] = None

        # The last Report day of the results, included, at most 366 days from `from`. Not after today, and today without it.
        to: Optional[datetime.date] = None

        # The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version
        version: Optional[int] = None

    
    @dataclass
    class ReportRequestBuilderGetRequestConfiguration(RequestConfiguration[ReportRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

