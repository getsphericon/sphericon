from __future__ import annotations
from collections.abc import Callable
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.request_adapter import RequestAdapter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .item.with_enrollment_item_request_builder import WithEnrollmentItemRequestBuilder

class EnrollmentsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /enrollments
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new EnrollmentsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/enrollments", path_parameters)
    
    def by_enrollment_id(self,enrollment_id: str) -> WithEnrollmentItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.enrollments.item collection
        param enrollment_id: The id of the Enrollment to read
        Returns: WithEnrollmentItemRequestBuilder
        """
        if enrollment_id is None:
            raise TypeError("enrollment_id cannot be null.")
        from .item.with_enrollment_item_request_builder import WithEnrollmentItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["enrollmentId"] = enrollment_id
        return WithEnrollmentItemRequestBuilder(self.request_adapter, url_tpl_params)
    

