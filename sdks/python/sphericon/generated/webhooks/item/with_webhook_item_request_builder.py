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
    from ...models.problem_details import ProblemDetails
    from ...models.update_webhook_input import UpdateWebhookInput
    from ...models.webhook_resource import WebhookResource
    from .attempts.attempts_request_builder import AttemptsRequestBuilder
    from .redeliveries.redeliveries_request_builder import RedeliveriesRequestBuilder
    from .secret_rotations.secret_rotations_request_builder import SecretRotationsRequestBuilder
    from .test_deliveries.test_deliveries_request_builder import TestDeliveriesRequestBuilder

class WithWebhookItemRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /webhooks/{webhookId}
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WithWebhookItemRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/webhooks/{webhookId}", path_parameters)
    
    async def delete(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> None:
        """
        Delete a Webhook endpoint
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
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[WebhookResource]:
        """
        Read a Webhook endpoint by its id. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[WebhookResource]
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
        from ...models.webhook_resource import WebhookResource

        return await self.request_adapter.send_async(request_info, WebhookResource, error_mapping)
    
    async def patch(self,body: UpdateWebhookInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[WebhookResource]:
        """
        Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
        param body: Request body for updating a webhook endpoint
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[WebhookResource]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_patch_request_information(
            body, request_configuration
        )
        from ...models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "412": ProblemDetails,
            "428": ProblemDetails,
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ...models.webhook_resource import WebhookResource

        return await self.request_adapter.send_async(request_info, WebhookResource, error_mapping)
    
    def to_delete_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Delete a Webhook endpoint
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.DELETE, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/problem+json")
        return request_info
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read a Webhook endpoint by its id. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_patch_request_information(self,body: UpdateWebhookInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Update a webhook endpoint. Keeping or selecting Suppression events also requires suppressions:write, and `audit.entry` audit:read.
        param body: Request body for updating a webhook endpoint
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
    
    def with_url(self,raw_url: str) -> WithWebhookItemRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: WithWebhookItemRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return WithWebhookItemRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def attempts(self) -> AttemptsRequestBuilder:
        """
        The attempts property
        """
        from .attempts.attempts_request_builder import AttemptsRequestBuilder

        return AttemptsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def redeliveries(self) -> RedeliveriesRequestBuilder:
        """
        The redeliveries property
        """
        from .redeliveries.redeliveries_request_builder import RedeliveriesRequestBuilder

        return RedeliveriesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def secret_rotations(self) -> SecretRotationsRequestBuilder:
        """
        The secretRotations property
        """
        from .secret_rotations.secret_rotations_request_builder import SecretRotationsRequestBuilder

        return SecretRotationsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def test_deliveries(self) -> TestDeliveriesRequestBuilder:
        """
        The testDeliveries property
        """
        from .test_deliveries.test_deliveries_request_builder import TestDeliveriesRequestBuilder

        return TestDeliveriesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class WithWebhookItemRequestBuilderDeleteRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithWebhookItemRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithWebhookItemRequestBuilderPatchRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

