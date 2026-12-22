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
    from ...models.connection_resource import ConnectionResource
    from ...models.problem_details import ProblemDetails
    from ...models.update_connection_input import UpdateConnectionInput
    from .authorization.authorization_request_builder import AuthorizationRequestBuilder
    from .checks.checks_request_builder import ChecksRequestBuilder
    from .customer_import.customer_import_request_builder import CustomerImportRequestBuilder
    from .dependencies.dependencies_request_builder import DependenciesRequestBuilder
    from .event_import.event_import_request_builder import EventImportRequestBuilder
    from .order_import.order_import_request_builder import OrderImportRequestBuilder
    from .pause.pause_request_builder import PauseRequestBuilder
    from .resume.resume_request_builder import ResumeRequestBuilder
    from .sender_options.sender_options_request_builder import SenderOptionsRequestBuilder
    from .store_order_deliveries.store_order_deliveries_request_builder import StoreOrderDeliveriesRequestBuilder
    from .topic_subscriptions.topic_subscriptions_request_builder import TopicSubscriptionsRequestBuilder

class WithConnectionItemRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /connections/{connectionId}
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WithConnectionItemRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/connections/{connectionId}", path_parameters)
    
    async def delete(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> None:
        """
        Remove an unused Connection and its authorization.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: None
        """
        request_info = self.to_delete_request_information(
            request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        return await self.request_adapter.send_no_response_content_async(request_info, error_mapping)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ConnectionResource]:
        """
        Read a Connection's metadata.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ConnectionResource]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ...models.connection_resource import ConnectionResource

        return await self.request_adapter.send_async(request_info, ConnectionResource, error_mapping)
    
    async def patch(self,body: UpdateConnectionInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ConnectionResource]:
        """
        Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
        param body: Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ConnectionResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_patch_request_information(
            body, request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ...models.connection_resource import ConnectionResource

        return await self.request_adapter.send_async(request_info, ConnectionResource, error_mapping)
    
    def to_delete_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Remove an unused Connection and its authorization.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.DELETE, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/problem+json")
        return request_info
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read a Connection's metadata.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_patch_request_information(self,body: UpdateConnectionInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
        param body: Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = RequestInformation(Method.PATCH, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        request_info.set_content_from_parsable(self.request_adapter, "application/merge-patch+json", body)
        return request_info
    
    def with_url(self,raw_url: str) -> WithConnectionItemRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: WithConnectionItemRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return WithConnectionItemRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def authorization(self) -> AuthorizationRequestBuilder:
        """
        The authorization property
        """
        from .authorization.authorization_request_builder import AuthorizationRequestBuilder

        return AuthorizationRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def checks(self) -> ChecksRequestBuilder:
        """
        The checks property
        """
        from .checks.checks_request_builder import ChecksRequestBuilder

        return ChecksRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def customer_import(self) -> CustomerImportRequestBuilder:
        """
        The customerImport property
        """
        from .customer_import.customer_import_request_builder import CustomerImportRequestBuilder

        return CustomerImportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def dependencies(self) -> DependenciesRequestBuilder:
        """
        The dependencies property
        """
        from .dependencies.dependencies_request_builder import DependenciesRequestBuilder

        return DependenciesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def event_import(self) -> EventImportRequestBuilder:
        """
        The eventImport property
        """
        from .event_import.event_import_request_builder import EventImportRequestBuilder

        return EventImportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def order_import(self) -> OrderImportRequestBuilder:
        """
        The orderImport property
        """
        from .order_import.order_import_request_builder import OrderImportRequestBuilder

        return OrderImportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def pause(self) -> PauseRequestBuilder:
        """
        The pause property
        """
        from .pause.pause_request_builder import PauseRequestBuilder

        return PauseRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def resume(self) -> ResumeRequestBuilder:
        """
        The resume property
        """
        from .resume.resume_request_builder import ResumeRequestBuilder

        return ResumeRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def sender_options(self) -> SenderOptionsRequestBuilder:
        """
        The senderOptions property
        """
        from .sender_options.sender_options_request_builder import SenderOptionsRequestBuilder

        return SenderOptionsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def store_order_deliveries(self) -> StoreOrderDeliveriesRequestBuilder:
        """
        The storeOrderDeliveries property
        """
        from .store_order_deliveries.store_order_deliveries_request_builder import StoreOrderDeliveriesRequestBuilder

        return StoreOrderDeliveriesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def topic_subscriptions(self) -> TopicSubscriptionsRequestBuilder:
        """
        The topicSubscriptions property
        """
        from .topic_subscriptions.topic_subscriptions_request_builder import TopicSubscriptionsRequestBuilder

        return TopicSubscriptionsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class WithConnectionItemRequestBuilderDeleteRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithConnectionItemRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithConnectionItemRequestBuilderPatchRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

