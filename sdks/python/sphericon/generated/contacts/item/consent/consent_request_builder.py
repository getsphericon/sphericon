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
    from ....models.contact_consent import ContactConsent
    from ....models.problem_details import ProblemDetails

class ConsentRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /contacts/{contactId}/consent
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new ConsentRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/contacts/{contactId}/consent", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[ContactConsent]:
        """
        Read a contact's consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[ContactConsent]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.contact_consent import ContactConsent

        return await self.request_adapter.send_async(request_info, ContactConsent, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read a contact's consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> ConsentRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: ConsentRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return ConsentRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class ConsentRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

