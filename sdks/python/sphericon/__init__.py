from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from urllib.parse import urlsplit

from kiota_abstractions.authentication.api_key_authentication_provider import (
    ApiKeyAuthenticationProvider,
    KeyLocation,
)
from kiota_http.httpx_request_adapter import HttpxRequestAdapter
from kiota_http.kiota_client_factory import KiotaClientFactory

from .generated.api_client import ApiClient
from .generated.models.api_version import ApiVersion


# The contract's production server.
_PRODUCTION_URL = "https://api.sphericon.app"


@asynccontextmanager
async def connect(token: str, *, api_url: str = _PRODUCTION_URL) -> AsyncIterator[ApiClient]:
    """Open a client of the external API and close its HTTP pool on exit.

    api_url is the API URL of an instance you host yourself, such as https://crm.example.com/api.
    """
    host = urlsplit(api_url).hostname
    if not host:
        raise ValueError("An absolute API URL is required")
    auth = ApiKeyAuthenticationProvider(KeyLocation.Header, f"Bearer {token}", "Authorization", [host])
    async with KiotaClientFactory.create_with_default_middleware() as http:
        # The API version this SDK was generated against, the contract's latest: sent on every request.
        http.headers["Sphericon-Version"] = list(ApiVersion)[-1].value
        adapter = HttpxRequestAdapter(auth, http_client=http)
        adapter.base_url = api_url.rstrip("/")
        yield ApiClient(adapter)
