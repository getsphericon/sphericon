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
    from ..models.problem_details import ProblemDetails
    from ..models.workspace_resource import WorkspaceResource
    from .control_group_report.control_group_report_request_builder import ControlGroupReportRequestBuilder
    from .sending_rules.sending_rules_request_builder import SendingRulesRequestBuilder

class WorkspaceRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /workspace
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WorkspaceRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/workspace", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> Optional[WorkspaceResource]:
        """
        Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone and Send cap. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read `consentStatementRequired` too: while true, marketing email is refused until aperson states the Consent statement in the console. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read-only: nooperation changes the Send cap, the postal address, confirmed opt-in or the Engagement trackingdefault.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[WorkspaceResource]
        """
        request_info = self.to_get_request_information(
            request_configuration
        )
        from ..models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ..models.workspace_resource import WorkspaceResource

        return await self.request_adapter.send_async(request_info, WorkspaceResource, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[QueryParameters]] = None) -> RequestInformation:
        """
        Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone and Send cap. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read `consentStatementRequired` too: while true, marketing email is refused until aperson states the Consent statement in the console. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read-only: nooperation changes the Send cap, the postal address, confirmed opt-in or the Engagement trackingdefault.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def with_url(self,raw_url: str) -> WorkspaceRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: WorkspaceRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return WorkspaceRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def control_group_report(self) -> ControlGroupReportRequestBuilder:
        """
        The controlGroupReport property
        """
        from .control_group_report.control_group_report_request_builder import ControlGroupReportRequestBuilder

        return ControlGroupReportRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def sending_rules(self) -> SendingRulesRequestBuilder:
        """
        The sendingRules property
        """
        from .sending_rules.sending_rules_request_builder import SendingRulesRequestBuilder

        return SendingRulesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class WorkspaceRequestBuilderGetRequestConfiguration(RequestConfiguration[QueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

