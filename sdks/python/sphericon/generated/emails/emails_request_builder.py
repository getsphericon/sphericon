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
    from ..models.message_resource import MessageResource
    from ..models.problem_details import ProblemDetails
    from ..models.send_transactional_email_input import SendTransactionalEmailInput
    from .lint.lint_request_builder import LintRequestBuilder
    from .schema.schema_request_builder import SchemaRequestBuilder

class EmailsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /emails
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new EmailsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/emails", path_parameters)
    
    async def post(self,body: SendTransactionalEmailInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[MessageResource]:
        """
        Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider's answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template's currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe — transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
        param body: Send a single transactional email by rendering a referenced template.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[MessageResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_post_request_information(
            body, request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.message_resource import MessageResource

        return await self.request_adapter.send_async(request_info, MessageResource, error_mapping)
    
    def to_post_request_information(self,body: SendTransactionalEmailInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider's answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template's currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe — transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
        param body: Send a single transactional email by rendering a referenced template.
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
    
    def with_url(self,raw_url: str) -> EmailsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: EmailsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return EmailsRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def lint(self) -> LintRequestBuilder:
        """
        The lint property
        """
        from .lint.lint_request_builder import LintRequestBuilder

        return LintRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def schema(self) -> SchemaRequestBuilder:
        """
        The schema property
        """
        from .schema.schema_request_builder import SchemaRequestBuilder

        return SchemaRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class EmailsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

