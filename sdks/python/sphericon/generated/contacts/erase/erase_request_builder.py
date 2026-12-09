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

class EraseRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /contacts/erase
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new EraseRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/contacts/erase{?email,visitorId}", path_parameters)
    
    async def delete(self,request_configuration: Optional[RequestConfiguration[EraseRequestBuilderDeleteQueryParameters]] = None) -> None:
        """
        Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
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
    
    def to_delete_request_information(self,request_configuration: Optional[RequestConfiguration[EraseRequestBuilderDeleteQueryParameters]] = None) -> RequestInformation:
        """
        Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.DELETE, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/problem+json")
        return request_info
    
    def with_url(self,raw_url: str) -> EraseRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: EraseRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return EraseRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class EraseRequestBuilderDeleteQueryParameters():
        """
        Erase by an identifier other than the contact id (GDPR Art. 17): by `email`(also anonymizes delivery records to an address that never had a contact) orby `visitorId` (an anonymous visitor and its events). Exactly one of the two.The same rules as deleting by id apply. Requires the contacts:erase scope.
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "visitor_id":
                return "visitorId"
            if original_name == "email":
                return "email"
            return original_name
        
        # The email address to erase
        email: Optional[str] = None

        # The anonymous visitor id to erase
        visitor_id: Optional[str] = None

    
    @dataclass
    class EraseRequestBuilderDeleteRequestConfiguration(RequestConfiguration[EraseRequestBuilderDeleteQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

