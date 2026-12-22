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
    from ..models.problem_details import ProblemDetails
    from ..models.set_tracking_domain_input import SetTrackingDomainInput
    from ..models.tracking_domain_list import TrackingDomainList
    from ..models.tracking_domain_resource import TrackingDomainResource
    from .item.with_tracking_domain_item_request_builder import WithTrackingDomainItemRequestBuilder

class TrackingDomainsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /tracking-domains
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new TrackingDomainsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/tracking-domains", path_parameters)
    
    def by_tracking_domain_id(self,tracking_domain_id: str) -> WithTrackingDomainItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.trackingDomains.item collection
        param tracking_domain_id: The id of the Tracking domain
        Returns: WithTrackingDomainItemRequestBuilder
        """
        if tracking_domain_id is None:
            raise TypeError("tracking_domain_id cannot be null.")
        from .item.with_tracking_domain_item_request_builder import WithTrackingDomainItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["trackingDomainId"] = tracking_domain_id
        return WithTrackingDomainItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[TrackingDomainList]:
        """
        List the Workspace's Tracking domains: the current one, the replacement, then the retired ones, every one in one response (ADR 0222). Empty while the Instance offers none.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[TrackingDomainList]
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
        from ..models.tracking_domain_list import TrackingDomainList

        return await self.request_adapter.send_async(request_info, TrackingDomainList, error_mapping)
    
    async def post(self,body: SetTrackingDomainInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[TrackingDomainResource]:
        """
        Create a Tracking domain of the Workspace. With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is refused; 404 when the Instance offers no Tracking domains.
        param body: Set the Workspace's Tracking domain
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[TrackingDomainResource]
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
        from ..models.tracking_domain_resource import TrackingDomainResource

        return await self.request_adapter.send_async(request_info, TrackingDomainResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        List the Workspace's Tracking domains: the current one, the replacement, then the retired ones, every one in one response (ADR 0222). Empty while the Instance offers none.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: SetTrackingDomainInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Create a Tracking domain of the Workspace. With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is refused; 404 when the Instance offers no Tracking domains.
        param body: Set the Workspace's Tracking domain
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
    
    def with_url(self,raw_url: str) -> TrackingDomainsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: TrackingDomainsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return TrackingDomainsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class TrackingDomainsRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class TrackingDomainsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

