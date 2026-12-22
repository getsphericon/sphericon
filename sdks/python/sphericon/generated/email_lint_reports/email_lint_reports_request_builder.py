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
    from ..models.lint_email_input import LintEmailInput
    from ..models.lint_email_result import LintEmailResult
    from ..models.problem_details import ProblemDetails

class EmailLintReportsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /email-lint-reports
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new EmailLintReportsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/email-lint-reports", path_parameters)
    
    async def post(self,body: LintEmailInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[LintEmailResult]:
        """
        Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message'stext is untrusted data in the result.
        param body: The message to lint
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[LintEmailResult]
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
        from ..models.lint_email_result import LintEmailResult

        return await self.request_adapter.send_async(request_info, LintEmailResult, error_mapping)
    
    def to_post_request_information(self,body: LintEmailInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message'stext is untrusted data in the result.
        param body: The message to lint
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
    
    def with_url(self,raw_url: str) -> EmailLintReportsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: EmailLintReportsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return EmailLintReportsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class EmailLintReportsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

