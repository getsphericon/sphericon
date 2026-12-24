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
    from ...models.contact_resource import ContactResource
    from ...models.problem_details import ProblemDetails
    from ...models.update_contact_input import UpdateContactInput
    from .confirmation_requests.confirmation_requests_request_builder import ConfirmationRequestsRequestBuilder
    from .consent.consent_request_builder import ConsentRequestBuilder
    from .data_exports.data_exports_request_builder import DataExportsRequestBuilder
    from .messages.messages_request_builder import MessagesRequestBuilder
    from .tags.tags_request_builder import TagsRequestBuilder
    from .telegram_start_links.telegram_start_links_request_builder import TelegramStartLinksRequestBuilder

class WithContactItemRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /contacts/{contactId}
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WithContactItemRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/contacts/{contactId}", path_parameters)
    
    async def delete(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> None:
        """
        Erase a contact (GDPR Art. 17): its personal data is removed, delivery records are anonymized and its opt-outs survive. Requires the contacts:erase scope.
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
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ContactResource]:
        """
        Read a Contact by its id. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ContactResource]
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
        from ...models.contact_resource import ContactResource

        return await self.request_adapter.send_async(request_info, ContactResource, error_mapping)
    
    async def patch(self,body: UpdateContactInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ContactResource]:
        """
        Update a Contact by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision
        param body: Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keepsits value and `null` clears it. The Contact's Revision is the request's `If-Match`, not a field.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ContactResource]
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
        from ...models.contact_resource import ContactResource

        return await self.request_adapter.send_async(request_info, ContactResource, error_mapping)
    
    def to_delete_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Erase a contact (GDPR Art. 17): its personal data is removed, delivery records are anonymized and its opt-outs survive. Requires the contacts:erase scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.DELETE, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/problem+json")
        return request_info
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read a Contact by its id. The answer's `ETag` is its Revision
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_patch_request_information(self,body: UpdateContactInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Update a Contact by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision
        param body: Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keepsits value and `null` clears it. The Contact's Revision is the request's `If-Match`, not a field.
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
    
    def with_url(self,raw_url: str) -> WithContactItemRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: WithContactItemRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return WithContactItemRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def confirmation_requests(self) -> ConfirmationRequestsRequestBuilder:
        """
        The confirmationRequests property
        """
        from .confirmation_requests.confirmation_requests_request_builder import ConfirmationRequestsRequestBuilder

        return ConfirmationRequestsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def consent(self) -> ConsentRequestBuilder:
        """
        The consent property
        """
        from .consent.consent_request_builder import ConsentRequestBuilder

        return ConsentRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def data_exports(self) -> DataExportsRequestBuilder:
        """
        The dataExports property
        """
        from .data_exports.data_exports_request_builder import DataExportsRequestBuilder

        return DataExportsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def messages(self) -> MessagesRequestBuilder:
        """
        The messages property
        """
        from .messages.messages_request_builder import MessagesRequestBuilder

        return MessagesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def tags(self) -> TagsRequestBuilder:
        """
        The tags property
        """
        from .tags.tags_request_builder import TagsRequestBuilder

        return TagsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def telegram_start_links(self) -> TelegramStartLinksRequestBuilder:
        """
        The telegramStartLinks property
        """
        from .telegram_start_links.telegram_start_links_request_builder import TelegramStartLinksRequestBuilder

        return TelegramStartLinksRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class WithContactItemRequestBuilderDeleteRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithContactItemRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class WithContactItemRequestBuilderPatchRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

