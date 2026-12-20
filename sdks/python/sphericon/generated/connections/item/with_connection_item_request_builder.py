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
    from .check.check_request_builder import CheckRequestBuilder
    from .dependencies.dependencies_request_builder import DependenciesRequestBuilder
    from .order_events.order_events_request_builder import OrderEventsRequestBuilder
    from .order_import.order_import_request_builder import OrderImportRequestBuilder
    from .preview_customer_import.preview_customer_import_request_builder import PreviewCustomerImportRequestBuilder
    from .revoke_oauth.revoke_oauth_request_builder import RevokeOauthRequestBuilder
    from .run_customer_import.run_customer_import_request_builder import RunCustomerImportRequestBuilder
    from .sender_options.sender_options_request_builder import SenderOptionsRequestBuilder
    from .set_customer_import.set_customer_import_request_builder import SetCustomerImportRequestBuilder
    from .set_order_subscription.set_order_subscription_request_builder import SetOrderSubscriptionRequestBuilder
    from .set_pause.set_pause_request_builder import SetPauseRequestBuilder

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
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ...models.connection_resource import ConnectionResource

        return await self.request_adapter.send_async(request_info, ConnectionResource, error_mapping)
    
    async def put(self,body: UpdateConnectionInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ConnectionResource]:
        """
        Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
        param body: Update the Connection's name. Supplied settings are verified for the same Provider account before saving.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ConnectionResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_put_request_information(
            body, request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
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
    
    def to_put_request_information(self,body: UpdateConnectionInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
        param body: Update the Connection's name. Supplied settings are verified for the same Provider account before saving.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = RequestInformation(Method.PUT, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        request_info.set_content_from_parsable(self.request_adapter, "application/json", body)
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
    def check(self) -> CheckRequestBuilder:
        """
        The check property
        """
        from .check.check_request_builder import CheckRequestBuilder

        return CheckRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def dependencies(self) -> DependenciesRequestBuilder:
        """
        The dependencies property
        """
        from .dependencies.dependencies_request_builder import DependenciesRequestBuilder

        return DependenciesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def order_events(self) -> OrderEventsRequestBuilder:
        """
        The orderEvents property
        """
        from .order_events.order_events_request_builder import OrderEventsRequestBuilder

        return OrderEventsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def order_import(self) -> OrderImportRequestBuilder:
        """
        The orderImport property
        """
        from .order_import.order_import_request_builder import OrderImportRequestBuilder

        return OrderImportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def preview_customer_import(self) -> PreviewCustomerImportRequestBuilder:
        """
        The previewCustomerImport property
        """
        from .preview_customer_import.preview_customer_import_request_builder import PreviewCustomerImportRequestBuilder

        return PreviewCustomerImportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def revoke_oauth(self) -> RevokeOauthRequestBuilder:
        """
        The revokeOauth property
        """
        from .revoke_oauth.revoke_oauth_request_builder import RevokeOauthRequestBuilder

        return RevokeOauthRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def run_customer_import(self) -> RunCustomerImportRequestBuilder:
        """
        The runCustomerImport property
        """
        from .run_customer_import.run_customer_import_request_builder import RunCustomerImportRequestBuilder

        return RunCustomerImportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def sender_options(self) -> SenderOptionsRequestBuilder:
        """
        The senderOptions property
        """
        from .sender_options.sender_options_request_builder import SenderOptionsRequestBuilder

        return SenderOptionsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def set_customer_import(self) -> SetCustomerImportRequestBuilder:
        """
        The setCustomerImport property
        """
        from .set_customer_import.set_customer_import_request_builder import SetCustomerImportRequestBuilder

        return SetCustomerImportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def set_order_subscription(self) -> SetOrderSubscriptionRequestBuilder:
        """
        The setOrderSubscription property
        """
        from .set_order_subscription.set_order_subscription_request_builder import SetOrderSubscriptionRequestBuilder

        return SetOrderSubscriptionRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def set_pause(self) -> SetPauseRequestBuilder:
        """
        The setPause property
        """
        from .set_pause.set_pause_request_builder import SetPauseRequestBuilder

        return SetPauseRequestBuilder(self.request_adapter, self.path_parameters)
    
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
    class WithConnectionItemRequestBuilderPutRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

