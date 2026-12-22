from __future__ import annotations
from collections.abc import Callable
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.request_adapter import RequestAdapter
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .item.with_webhook_attempt_item_request_builder import WithWebhookAttemptItemRequestBuilder

class WebhookAttemptsRequestBuilder(BaseRequestBuilder):
    """
    Builds and executes requests for operations under /webhook-attempts
    """
    def __init__(self,request_adapter: RequestAdapter, path_parameters: Union[str, dict[str, Any]]) -> None:
        """
        Instantiates a new WebhookAttemptsRequestBuilder and sets the default values.
        param path_parameters: The raw url or the url-template parameters for the request.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        super().__init__(request_adapter, "{+baseurl}/webhook-attempts", path_parameters)
    
    def by_webhook_attempt_id(self,webhook_attempt_id: str) -> WithWebhookAttemptItemRequestBuilder:
        """
        Gets an item from the sphericon.generated.webhookAttempts.item collection
        param webhook_attempt_id: Unique identifier
        Returns: WithWebhookAttemptItemRequestBuilder
        """
        if webhook_attempt_id is None:
            raise TypeError("webhook_attempt_id cannot be null.")
        from .item.with_webhook_attempt_item_request_builder import WithWebhookAttemptItemRequestBuilder

        url_tpl_params = get_path_parameters(self.path_parameters)
        url_tpl_params["webhookAttemptId"] = webhook_attempt_id
        return WithWebhookAttemptItemRequestBuilder(self.request_adapter, url_tpl_params)
    

