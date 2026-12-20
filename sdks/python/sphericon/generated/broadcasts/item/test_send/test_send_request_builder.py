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
    from ....models.test_send_email_broadcast_result import TestSendEmailBroadcastResult
    from .test_send_broadcast_input import TestSendBroadcastInput

class TestSendRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /broadcasts/{broadcastId}/test-send
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new TestSendRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/broadcasts/{broadcastId}/test-send", path_parameters)
    
    async def post(self,body: TestSendBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[TestSendEmailBroadcastResult]:
        """
        Send a rendered preview of a broadcast with sample merge data to the address or phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Email is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it; SMS answers 204. Telegram has no Test send. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address, and any phone number, is refused with 400 (ADR 0132).
        param body: Request body for a Test send, by the broadcast's `channel`. Telegram has no Test send: the author would need a Binding of their own (ADR 0080).
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[TestSendEmailBroadcastResult]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_post_request_information(
            body, request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.test_send_email_broadcast_result import TestSendEmailBroadcastResult

        return await self.request_adapter.send_async(request_info, TestSendEmailBroadcastResult, error_mapping)
    
    def to_post_request_information(self,body: TestSendBroadcastInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Send a rendered preview of a broadcast with sample merge data to the address or phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Email is the mail a send of the broadcast makes, with the unsubscribe footer, the wrapped links and the open pixel inert (ADR 0256), and answers the From address the preview went out from, the `sender` that made it and whether a Test inbox captured it; SMS answers 204. Telegram has no Test send. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address, and any phone number, is refused with 400 (ADR 0132).
        param body: Request body for a Test send, by the broadcast's `channel`. Telegram has no Test send: the author would need a Binding of their own (ADR 0080).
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
    
    def with_url(self,raw_url: str) -> TestSendRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: TestSendRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return TestSendRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class TestSendRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

