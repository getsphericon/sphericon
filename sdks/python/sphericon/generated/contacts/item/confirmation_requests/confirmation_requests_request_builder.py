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
    from ....models.confirmation_request_result import ConfirmationRequestResult
    from ....models.problem_details import ProblemDetails

class ConfirmationRequestsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /contacts/{contactId}/confirmation-requests
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new ConfirmationRequestsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/contacts/{contactId}/confirmation-requests", path_parameters)
    
    async def post(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ConfirmationRequestResult]:
        """
        Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it issent by a job through the Workspace's confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ConfirmationRequestResult]
        """
        request_info = self.to_post_request_information(
            request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.confirmation_request_result import ConfirmationRequestResult

        return await self.request_adapter.send_async(request_info, ConfirmationRequestResult, error_mapping)
    
    def to_post_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it issent by a job through the Workspace's confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.POST, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> ConfirmationRequestsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: ConfirmationRequestsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return ConfirmationRequestsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class ConfirmationRequestsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

