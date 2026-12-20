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
    from ..models.engagement_tracking_consent_list import EngagementTrackingConsentList
    from ..models.problem_details import ProblemDetails
    from ..models.recorded_engagement_tracking_consent import RecordedEngagementTrackingConsent
    from ..models.record_engagement_tracking_input import RecordEngagementTrackingInput
    from .item.with_engagement_tracking_consent_item_request_builder import WithEngagementTrackingConsentItemRequestBuilder

class EngagementTrackingConsentsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /engagement-tracking-consents
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new EngagementTrackingConsentsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/engagement-tracking-consents{?cursor,limit}", path_parameters)
    
    def by_engagement_tracking_consent_id(self,engagement_tracking_consent_id: str) -> WithEngagementTrackingConsentItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.engagementTrackingConsents.item collection
        param engagement_tracking_consent_id: The id of the engagement tracking consent
        Returns: WithEngagementTrackingConsentItemRequestBuilder
        """
        if engagement_tracking_consent_id is None:
            raise TypeError("engagement_tracking_consent_id cannot be null.")
        from .item.with_engagement_tracking_consent_item_request_builder import WithEngagementTrackingConsentItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["engagementTrackingConsentId"] = engagement_tracking_consent_id
        return WithEngagementTrackingConsentItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[EngagementTrackingConsentsRequestBuilderGetQueryParameters]] = None) -> Optional[EngagementTrackingConsentList]:
        """
        List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[EngagementTrackingConsentList]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.engagement_tracking_consent_list import EngagementTrackingConsentList

        return await self.request_adapter.send_async(request_info, EngagementTrackingConsentList, error_mapping)
    
    async def post(self,body: RecordEngagementTrackingInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[RecordedEngagementTrackingConsent]:
        """
        Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `<channel>.engagement_tracking_denied` event; a `granted`is kept in `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
        param body: An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[RecordedEngagementTrackingConsent]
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
        from ..models.recorded_engagement_tracking_consent import RecordedEngagementTrackingConsent

        return await self.request_adapter.send_async(request_info, RecordedEngagementTrackingConsent, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[EngagementTrackingConsentsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_post_request_information(self,body: RecordEngagementTrackingInput, request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Record whether a destination agreed to have its opens and clicks tracked, as an `imported`consent collected outside sphericon (a consent banner, an account setting). A `denied` alwaysapplies, and is kept in the immutable `<channel>.engagement_tracking_denied` event; a `granted`is kept in `<channel>.engagement_tracking_granted` and is refused with a conflict over a standing`denied`: only the person can lift a refusal. An observation that occurred before the consentstanding changes nothing and is answered as `superseded`; of two of the same moment therefusal wins.
        param body: An Engagement tracking consent the customer collected for a Destination (ADR 0120), recorded as `imported`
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
    
    def with_url(self,raw_url: str) -> EngagementTrackingConsentsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: EngagementTrackingConsentsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return EngagementTrackingConsentsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class EngagementTrackingConsentsRequestBuilderGetQueryParameters():
        """
        List the Engagement tracking consents that are recorded, a page at a time. The list has no address filter: an address is looked up with `POST /destinations/lookup`.
        """
        # The `nextCursor` of the page before, opaque; absent for the first page
        cursor: Optional[str] = None

        # Most items on the page: 25 when absent, at most 100; a larger limit is refused
        limit: Optional[int] = None

    
    @dataclass
    class EngagementTrackingConsentsRequestBuilderGetRequestConfiguration(RequestConfiguration[EngagementTrackingConsentsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class EngagementTrackingConsentsRequestBuilderPostRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

