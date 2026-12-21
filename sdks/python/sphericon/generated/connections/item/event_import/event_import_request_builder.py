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
    from ....models.event_import_settings import EventImportSettings
    from ....models.problem_details import ProblemDetails
    from ....models.set_event_import_input import SetEventImportInput
    from .run.run_request_builder import RunRequestBuilder

class EventImportRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /connections/{connectionId}/event-import
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new EventImportRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/connections/{connectionId}/event-import?streamId={streamId}", path_parameters)
    
    async def get(self,request_configuration: Optional[RequestConfiguration[EventImportRequestBuilderGetQueryParameters]] = None) -> Optional[EventImportSettings]:
        """
        Read the saved configuration and progress of a historical Event stream.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[EventImportSettings]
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
        from ....models.event_import_settings import EventImportSettings

        return await self.request_adapter.send_async(request_info, EventImportSettings, error_mapping)
    
    async def patch(self,body: SetEventImportInput, request_configuration: Optional[RequestConfiguration[EventImportRequestBuilderPatchQueryParameters]] = None) -> Optional[EventImportSettings]:
        """
        Save the configuration of a historical Event stream.
        param body: A source-declared historical Event stream configuration.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: Optional[EventImportSettings]
        """
        if body is None:
            raise TypeError("body cannot be null.")
        request_info = self.to_patch_request_information(
            body, request_configuration
        )
        from ....models.problem_details import ProblemDetails

        error_mapping: dict[str, type[ParsableFactory]] = {
            "429": ProblemDetails,
            "XXX": ProblemDetails,
        }
        if not self.request_adapter:
            raise Exception("Http core is null") 
        from ....models.event_import_settings import EventImportSettings

        return await self.request_adapter.send_async(request_info, EventImportSettings, error_mapping)
    
    def to_get_request_information(self,request_configuration: Optional[RequestConfiguration[EventImportRequestBuilderGetQueryParameters]] = None) -> RequestInformation:
        """
        Read the saved configuration and progress of a historical Event stream.
        param request_configuration: Configuration for the request such as headers, query parameters, and middleware options.
        Returns: RequestInformation
        """
        request_info = RequestInformation(Method.GET, self.url_template, self.path_parameters)
        request_info.configure(request_configuration)
        request_info.headers.try_add("Accept", "application/json")
        return request_info
    
    def to_patch_request_information(self,body: SetEventImportInput, request_configuration: Optional[RequestConfiguration[EventImportRequestBuilderPatchQueryParameters]] = None) -> RequestInformation:
        """
        Save the configuration of a historical Event stream.
        param body: A source-declared historical Event stream configuration.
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
    
    def with_url(self,raw_url: str) -> EventImportRequestBuilder:
        """
        Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        param raw_url: The raw URL to use for the request builder.
        Returns: EventImportRequestBuilder
        """
        if raw_url is None:
            raise TypeError("raw_url cannot be null.")
        return EventImportRequestBuilder(self.request_adapter, raw_url)
    
    @property
    def run(self) -> RunRequestBuilder:
        """
        The run property
        """
        from .run.run_request_builder import RunRequestBuilder

        return RunRequestBuilder(self.request_adapter, self.path_parameters)
    
    @dataclass
    class EventImportRequestBuilderGetQueryParameters():
        """
        Read the saved configuration and progress of a historical Event stream.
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
    class EventImportRequestBuilderGetRequestConfiguration(RequestConfiguration[EventImportRequestBuilderGetQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    
    @dataclass
    class EventImportRequestBuilderPatchQueryParameters():
        """
        Save the configuration of a historical Event stream.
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
    class EventImportRequestBuilderPatchRequestConfiguration(RequestConfiguration[EventImportRequestBuilderPatchQueryParameters]):
        """
        Configuration for the request such as headers, query parameters, and middleware options.
        """
        warn("This class is deprecated. Please use the generic RequestConfiguration class generated by the generator.", DeprecationWarning)
    

