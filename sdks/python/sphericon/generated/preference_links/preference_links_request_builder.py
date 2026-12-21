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
    from ..models.create_preference_link_input import CreatePreferenceLinkInput
    from ..models.preference_link_resource import PreferenceLinkResource
    from ..models.problem_details import ProblemDetails

class PreferenceLinksRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /preference-links
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new PreferenceLinksRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/preference-links", path_parameters)
    
    async def post(self,body: CreatePreferenceLinkInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[PreferenceLinkResource]:
        """
        Make a link to the Preference page of an email address, for the "Email settings" button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
        param body: Request body for a link to a person's Preference page: the address travels in the body, never in a URL
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[PreferenceLinkResource]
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
        from ..models.preference_link_resource import PreferenceLinkResource

        return await self.request_adapter.send_async(request_info, PreferenceLinkResource, error_mapping)
    
    def to_post_request_information(self,body: CreatePreferenceLinkInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Make a link to the Preference page of an email address, for the "Email settings" button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
        param body: Request body for a link to a person's Preference page: the address travels in the body, never in a URL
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
    
    def with_url(self,raw_url: str) -> PreferenceLinksRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: PreferenceLinksRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return PreferenceLinksRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class PreferenceLinksRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

