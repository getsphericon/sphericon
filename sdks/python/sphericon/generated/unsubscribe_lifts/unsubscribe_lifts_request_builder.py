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
    from ..models.create_unsubscribe_input import CreateUnsubscribeInput
    from ..models.lift_unsubscribe_result import LiftUnsubscribeResult
    from ..models.problem_details import ProblemDetails

class UnsubscribeLiftsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /unsubscribe-lifts
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new UnsubscribeLiftsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/unsubscribe-lifts", path_parameters)
    
    async def post(self,body: CreateUnsubscribeInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[LiftUnsubscribeResult]:
        """
        Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast's unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
        param body: Request body for recording an unsubscribe
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[LiftUnsubscribeResult]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_post_request_information(
            body, request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.lift_unsubscribe_result import LiftUnsubscribeResult

        return await self.request_adapter.send_async(request_info, LiftUnsubscribeResult, error_mapping)
    
    def to_post_request_information(self,body: CreateUnsubscribeInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast's unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
        param body: Request body for recording an unsubscribe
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
    
    def with_url(self,raw_url: str) -> UnsubscribeLiftsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: UnsubscribeLiftsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return UnsubscribeLiftsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class UnsubscribeLiftsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

