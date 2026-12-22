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
    from .....models.customer_import_page_input import CustomerImportPageInput
    from .....models.customer_import_preview import CustomerImportPreview
    from .....models.problem_details import ProblemDetails

class PreviewsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /connections/{connectionId}/customer-import/previews
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new PreviewsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/connections/{connectionId}/customer-import/previews?streamId={streamId}", path_parameters)
    
    async def post(self,body: CustomerImportPageInput, request_configuration: Optional[RequestConfiguration[PreviewsRequestBuilderPostQueryParameters]] = None) -> Optional[CustomerImportPreview]:
        """
        Preview the fields in a page from the connected store.
        param body: The request body
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[CustomerImportPreview]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_post_request_information(
            body, request_configuration
        )
        from .....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from .....models.customer_import_preview import CustomerImportPreview

        return await self.request_adapter.send_async(request_info, CustomerImportPreview, error_mapping)
    
    def to_post_request_information(self,body: CustomerImportPageInput, request_configuration: Optional[RequestConfiguration[PreviewsRequestBuilderPostQueryParameters]] = None) -> RequestInformation:
        """
        Preview the fields in a page from the connected store.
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
    
    def with_url(self,raw_url: str) -> PreviewsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: PreviewsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return PreviewsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class PreviewsRequestBuilderPostQueryParameters():
        """
        Preview the fields in a page from the connected store.
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "stream_id":
                return "streamId"
            return original_name
        
        # Stable Import stream identifier declared by the Data source.
        stream_id: Optional[str] = None

    
    @dataclass
    class PreviewsRequestBuilderPostRequestConfiguration(RequestConfiguration[PreviewsRequestBuilderPostQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

