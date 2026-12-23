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
    from ..models.create_sending_domain_input import CreateSendingDomainInput
    from ..models.problem_details import ProblemDetails
    from ..models.sending_domain_page import SendingDomainPage
    from ..models.sending_domain_resource import SendingDomainResource
    from .item.with_sending_domain_item_request_builder import WithSendingDomainItemRequestBuilder
    from .rates.rates_request_builder import RatesRequestBuilder

class SendingDomainsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /sending-domains
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new SendingDomainsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/sending-domains{?page,pageSize}", path_parameters)
    
    def by_sending_domain_id(self,sending_domain_id: str) -> WithSendingDomainItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.sendingDomains.item collection
        param sending_domain_id: The Sending domain ID.
        Returns: WithSendingDomainItemRequestBuilder
        """
        if sending_domain_id is None:
            raise TypeError("sending_domain_id cannot be null.")
        from .item.with_sending_domain_item_request_builder import WithSendingDomainItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["sendingDomainId"] = sending_domain_id
        return WithSendingDomainItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[SendingDomainsRequestBuilderGetQueryParameters]] = None) -> Optional[SendingDomainPage]:
        """
        List Sending domains, a page at a time
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SendingDomainPage]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.sending_domain_page import SendingDomainPage

        return await self.request_adapter.send_async(request_info, SendingDomainPage, error_mapping)
    
    async def post(self,body: CreateSendingDomainInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[SendingDomainResource]:
        """
        Create a Sending domain. The answer holds the DNS records to publish
        param body: Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SendingDomainResource]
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
        from ..models.sending_domain_resource import SendingDomainResource

        return await self.request_adapter.send_async(request_info, SendingDomainResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[SendingDomainsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List Sending domains, a page at a time
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: CreateSendingDomainInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Create a Sending domain. The answer holds the DNS records to publish
        param body: Add a Sending domain; mints the DKIM keypair and returns the DNS records to publish.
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
    
    def with_url(self,raw_url: str) -> SendingDomainsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: SendingDomainsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return SendingDomainsRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def rates(self) -> RatesRequestBuilder:
        """
        The rates property
        """
        from .rates.rates_request_builder import RatesRequestBuilder

        return RatesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class SendingDomainsRequestBuilderGetQueryParameters():
        """
        List Sending domains, a page at a time
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "page_size":
                return "pageSize"
            if original_name == "page":
                return "page"
            return original_name
        
        # The number of the page, from 1: 1 when absent. A page past the last one is empty
        page: Optional[int] = None

        # Most items on the page: 25 when absent, at most 100; a larger size is refused
        page_size: Optional[int] = None

    
    @dataclass
    class SendingDomainsRequestBuilderGetRequestConfiguration(RequestConfiguration[SendingDomainsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class SendingDomainsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

