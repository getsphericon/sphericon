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
    from ..models.confirmation_resource import ConfirmationResource
    from ..models.create_confirmation_input import CreateConfirmationInput
    from ..models.problem_details import ProblemDetails

class ConfirmationsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /confirmations
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new ConfirmationsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/confirmations", path_parameters)
    
    async def post(self,body: CreateConfirmationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ConfirmationResource]:
        """
        Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`marketing.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
        param body: Request body for recording consent collected outside sphericon
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ConfirmationResource]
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
        from ..models.confirmation_resource import ConfirmationResource

        return await self.request_adapter.send_async(request_info, ConfirmationResource, error_mapping)
    
    def to_post_request_information(self,body: CreateConfirmationInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`marketing.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
        param body: Request body for recording consent collected outside sphericon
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
    
    def with_url(self,raw_url: str) -> ConfirmationsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: ConfirmationsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return ConfirmationsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class ConfirmationsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

