"""A client calls the production API unless it is given the address of another instance."""

import asyncio

from sphericon import connect


async def called(*args: str, **kwargs: str) -> str:
    async with connect(*args, **kwargs) as client:
        # The adapter puts the address into a request as it makes the HTTP one.
        information = client.me.to_get_request_information()
        request = await client.request_adapter.convert_to_native_async(information)
        return str(request.url)


async def main() -> None:
    assert await called("token") == "https://api.sphericon.app/me"
    assert await called("token", api_url="https://crm.example.com/api/") == "https://crm.example.com/api/me"


asyncio.run(main())
