# Sphericon Python SDK

An asynchronous Python client of Sphericon's external API (`/api`), generated from its OpenAPI
document with Kiota. It needs Python 3.10 or later.

## Install

The package is not on PyPI yet; install it straight from GitHub:

```sh
pip install "sphericon @ git+https://github.com/getsphericon/sphericon.git#subdirectory=sdks/python"
```

Add `@<commit>` after `.git` to pin a commit. A local checkout installs with
`pip install /absolute/path/to/sdks/python`.

## Connect

Create an API token in the workspace's **Settings → Developers** and keep it on the server. Pass the
instance's HTTPS API URL, including `/api`. The asynchronous context manager closes the HTTP client
when the block ends:

```python
import asyncio
import os

from sphericon import connect

async def main():
    async with connect("https://example.com/api", os.environ["SPHERICON_API_TOKEN"]) as client:
        token = await client.auth.me.get()
        print(token.name)

asyncio.run(main())
```

Every request carries `Sphericon-Version`, the API version the client was generated against, so an
instance that upgrades does not change what your server is answered.
