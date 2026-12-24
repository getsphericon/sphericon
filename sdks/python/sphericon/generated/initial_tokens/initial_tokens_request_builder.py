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
    from ..models.create_api_token_input import CreateApiTokenInput
    from ..models.create_api_token_response import CreateApiTokenResponse
    from ..models.problem_details import ProblemDetails

class InitialTokensRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /initial-tokens
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new InitialTokensRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/initial-tokens", path_parameters)
    
    async def post(self,body: CreateApiTokenInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[CreateApiTokenResponse]:
        """
        Create the first API token of a Workspace from the Instance's bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
        param body: The request body
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[CreateApiTokenResponse]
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
        from ..models.create_api_token_response import CreateApiTokenResponse

        return await self.request_adapter.send_async(request_info, CreateApiTokenResponse, error_mapping)
    
    def to_post_request_information(self,body: CreateApiTokenInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Create the first API token of a Workspace from the Instance's bootstrap token, without any other credential. The bootstrap token works once: after the call that mints, every call that presents it is refused with 409 `bootstrap_token_spent`, also once the minted token is revoked, and further tokens are created by an Owner or Admin in the console. A refused input does not spend it. It takes no `Idempotency-Key`: keys are kept per API token, and this call is made with none
        param body: The request body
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
    
    def with_url(self,raw_url: str) -> InitialTokensRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: InitialTokensRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return InitialTokensRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class InitialTokensRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

