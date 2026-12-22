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
    from ....models.redeliver_webhook_input import RedeliverWebhookInput
    from ....models.webhook_redelivery import WebhookRedelivery

class RedeliveriesRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /webhooks/{webhookId}/redeliveries
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new RedeliveriesRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/webhooks/{webhookId}/redeliveries", path_parameters)
    
    async def post(self,body: RedeliverWebhookInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[WebhookRedelivery]:
        """
        Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
        param body: Request body for redelivering a kept delivery
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[WebhookRedelivery]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_post_request_information(
            body, request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.webhook_redelivery import WebhookRedelivery

        return await self.request_adapter.send_async(request_info, WebhookRedelivery, error_mapping)
    
    def to_post_request_information(self,body: RedeliverWebhookInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Send a kept delivery again, delivered or given up, with the same body and `webhook-id`, so a receiver that already has it drops it, signed at the time of sending. It is one attempt: no retry schedule, and a failure does not count toward disabling the endpoint. Answers `202`; the attempt appears in the attempt list with origin `redelivery`. A disabled endpoint answers `409` (`webhook_endpoint_disabled`); a delivery no longer kept, aged out after 30 days or erased with its Contact, answers `404`. Needs the webhooks:write scope.
        param body: Request body for redelivering a kept delivery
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
    
    def with_url(self,raw_url: str) -> RedeliveriesRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: RedeliveriesRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return RedeliveriesRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class RedeliveriesRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

