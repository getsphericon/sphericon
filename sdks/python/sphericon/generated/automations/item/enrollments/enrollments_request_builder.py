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
    from ....models.enrollment_status import EnrollmentStatus
    from ....models.problem_details import ProblemDetails
    from .enrollments_get_response import EnrollmentsGetResponse
    from .item.with_enrollment_item_request_builder import WithEnrollmentItemRequestBuilder

class EnrollmentsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /automations/{automation-id}/enrollments
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new EnrollmentsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/automations/{automation%2Did}/enrollments{?page,pageSize,status}", path_parameters)
    
    def by_enrollment_id(self,enrollment_id: str) -> WithEnrollmentItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.automations.item.enrollments.item collection
        param enrollment_id: Unique identifier of the item
        Returns: WithEnrollmentItemRequestBuilder
        """
        if enrollment_id is None:
            raise TypeError("enrollment_id cannot be null.")
        from .item.with_enrollment_item_request_builder import WithEnrollmentItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["enrollmentId"] = enrollment_id
        return WithEnrollmentItemRequestBuilder(self.request_adapter, url_tpl_params)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[EnrollmentsRequestBuilderGetQueryParameters]] = None) -> Optional[EnrollmentsGetResponse]:
        """
        List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[EnrollmentsGetResponse]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from .enrollments_get_response import EnrollmentsGetResponse

        return await self.request_adapter.send_async(request_info, EnrollmentsGetResponse, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[EnrollmentsRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> EnrollmentsRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: EnrollmentsRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return EnrollmentsRequestBuilder(self.request_adapter, raw_url)
    
    @dataclass
    class EnrollmentsRequestBuilderGetQueryParameters():
        """
        List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
        """
        def get_query_parameter(self,original_name: str) -> str:
            """
            Maps the query parameters names to their encoded names for the URI template parsing.
            param original_name: The original query parameter name in the class.
            Returns: str
            """
            if original_name is None:
                raise TypeError("original_name cannot be null.")
            if original_name == "page_size":
                return "pageSize"
            if original_name == "page":
                return "page"
            if original_name == "status":
                return "status"
            return original_name
        
        # Page number (1-based)
        page: Optional[int] = None

        # Page size
        page_size: Optional[int] = None

        # Only Enrollments in this status
        status: Optional[EnrollmentStatus] = None

    
    @dataclass
    class EnrollmentsRequestBuilderGetRequestConfiguration(RequestConfiguration[EnrollmentsRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

