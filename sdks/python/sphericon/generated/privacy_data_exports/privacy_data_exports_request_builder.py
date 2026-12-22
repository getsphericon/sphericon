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
    from ..models.contact_export_document import ContactExportDocument
    from ..models.privacy_request_input import PrivacyRequestInput
    from ..models.problem_details import ProblemDetails

class PrivacyDataExportsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /privacy-data-exports
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new PrivacyDataExportsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/privacy-data-exports", path_parameters)
    
    async def post(self,body: PrivacyRequestInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ContactExportDocument]:
        """
        Export everything held about the contact that holds one email address (a Privacy request), as`POST /contacts/{contactId}/data-exports` does. The address travels in the body, so that nopersonal data is in a URL (ADR 0222). It answers 404 when no contact holds the address.
        param body: The email address a Privacy request names. It travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ContactExportDocument]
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
        from ..models.contact_export_document import ContactExportDocument

        return await self.request_adapter.send_async(request_info, ContactExportDocument, error_mapping)
    
    def to_post_request_information(self,body: PrivacyRequestInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Export everything held about the contact that holds one email address (a Privacy request), as`POST /contacts/{contactId}/data-exports` does. The address travels in the body, so that nopersonal data is in a URL (ADR 0222). It answers 404 when no contact holds the address.
        param body: The email address a Privacy request names. It travels in the body: no address is ever put in a URL (ADR 0222, ADR 0330).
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
    
    def with_url(self,raw_url: str) -> PrivacyDataExportsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: PrivacyDataExportsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return PrivacyDataExportsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class PrivacyDataExportsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

