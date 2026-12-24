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
    from ...models.analytics_interval import AnalyticsInterval
    from ...models.analytics_overview_resource import AnalyticsOverviewResource
    from ...models.problem_details import ProblemDetails

class OverviewRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /analytics/overview
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new OverviewRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/analytics/overview{?from,interval,to}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[OverviewRequestBuilderGetQueryParameters]] = None) -> Optional[AnalyticsOverviewResource]:
        """
        Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[AnalyticsOverviewResource]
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
        from ...models.analytics_overview_resource import AnalyticsOverviewResource

        return await self.request_adapter.send_async(request_info, AnalyticsOverviewResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[OverviewRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> OverviewRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: OverviewRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return OverviewRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class OverviewRequestBuilderGetQueryParameters():
        """
        Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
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
            if original_name == "interval":
                return "interval"
            if original_name == "to":
                return "to"
            return original_name
        
        # The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
        from_: Optional[datetime.date] = None

        # Adds `series`, the same figures by day (a period of at most 92 days), week or month. The first and the last may be cut by the period.
        interval: Optional[AnalyticsInterval] = None

        # The last Report day, included, at most 366 days from `from`. Not after today, and today without it.
        to: Optional[datetime.date] = None

    
    @dataclass
    class OverviewRequestBuilderGetRequestConfiguration(RequestConfiguration[OverviewRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

