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
    from ..models.sending_domain_resource import SendingDomainResource
    from .item.sending_domains_item_request_builder import SendingDomainsItemRequestBuilder
    from .rates.rates_request_builder import RatesRequestBuilder
    from .sending_domains_get_response import SendingDomainsGetResponse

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
    
    def by_id(self,id: str) -> SendingDomainsItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.sendingDomains.item collection
        param id: Unique identifier
        Returns: SendingDomainsItemRequestBuilder
        """
        if id is None:
            raise TypeError("id cannot be null.")
        from .item.sending_domains_item_request_builder import SendingDomainsItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["id"] = id
        return SendingDomainsItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[SendingDomainsRequestBuilderGetQueryParameters]] = None) -> Optional[SendingDomainsGetResponse]:
        """
        List resources with pagination
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[SendingDomainsGetResponse]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from .sending_domains_get_response import SendingDomainsGetResponse

        return await self.request_adapter.send_async(request_info, SendingDomainsGetResponse, error_mapping)
    
    async def post(self,body: CreateSendingDomainInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[SendingDomainResource]:
        """
        Create a resource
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
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.sending_domain_resource import SendingDomainResource

        return await self.request_adapter.send_async(request_info, SendingDomainResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[SendingDomainsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List resources with pagination
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: CreateSendingDomainInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Create a resource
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
        List resources with pagination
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
        
        # Page number (1-based)
        page: Optional[int] = None

        # Page size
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
    

