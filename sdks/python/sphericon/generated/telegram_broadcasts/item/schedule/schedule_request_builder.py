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
    from ....models.schedule_broadcast_input import ScheduleBroadcastInput

class ScheduleRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /telegram-broadcasts/{broadcastId}/schedule
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new ScheduleRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/telegram-broadcasts/{broadcastId}/schedule", path_parameters)
    
    async def post(self,body: ScheduleBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[BroadcastSummary]:
        """
        Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment's latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). An email broadcast whose From (its own, else the integration's) is on no verified sending domain is a 400 naming `content.fromEmail` (ADR 0233). The schedule is a moment (`{kind: "moment", at}`) or a local time reached in each recipient's time zone (`{kind: "localTime", date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC−12, each recipient is sent at the time in its own zone (its Contact's, else the Workspace's, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
        param body: Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[BroadcastSummary]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_post_request_information(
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
    
    def to_post_request_information(self,body: ScheduleBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Schedule a draft or scheduled broadcast to send to its audience at a future time. Requires `If-Match`: a broadcast changed since is a 412 and is not scheduled. The answer carries `recipients`, the recipients it would take at that moment (ADR 0149). A draft pins its segment's latest version: recipients are resolved at send time from that version, so a later edit of the segment changes nothing for it until the broadcast is scheduled again, which pins the then latest version. An archived segment is refused. 409 when the integration it sends through cannot send (disabled or archived, or no default): a draft may name such an integration, only scheduling it is refused, and so is an archived broadcast, and one past draft and scheduled. An email broadcast is a 409 postal_address_required while the Workspace has no postal address (`postalAddress` of `GET /workspace`, set only in the console, ADR 0156) and a 409 consent_statement_required while `consentStatementRequired` of `GET /workspace` is true (stated only in the console, ADR 0268). An email broadcast whose From (its own, else the integration's) is on no verified sending domain is a 400 naming `content.fromEmail` (ADR 0233). The schedule is a moment (`{kind: "moment", at}`) or a local time reached in each recipient's time zone (`{kind: "localTime", date, time}`, ADR 0157): the send starts when the time comes in UTC+14 and ends when it comes in UTC−12, each recipient is sent at the time in its own zone (its Contact's, else the Workspace's, else UTC), and a local time that has already come in UTC+14 is a 409 local_time_passed naming the earliest date the time of day can still take. Send-class: needs the broadcasts:send scope, and mcp:send over MCP.
        param body: Request body for scheduling a broadcast. The broadcast's Revision is the request's `If-Match`: the one of what the person scheduling was shown, so a broadcast changed since is refused with 412 and is not scheduled.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = RequestInformation(Method.POST, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        request_info.set_content_from_parsable(self.request_adapter, "application/json", body)
        return request_info
    
    def with_url(self,raw_url: str) -> ScheduleRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: ScheduleRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return ScheduleRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class ScheduleRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

