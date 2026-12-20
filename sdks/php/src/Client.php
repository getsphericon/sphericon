<?php

declare(strict_types=1);

namespace Sphericon;

use Generator;
use GuzzleHttp\Psr7\Uri;
use Microsoft\Kiota\Http\GuzzleRequestAdapter;
use Microsoft\Kiota\Http\KiotaClientFactory;
use Sphericon\Generated\ApiClient;
use Sphericon\Generated\Contacts\ContactsRequestBuilderGetRequestConfiguration as ListContacts;
use Sphericon\Generated\Contacts\Item\WithContactItemRequestBuilderPatchRequestConfiguration;
use Sphericon\Generated\Models\ApiVersion;
use Sphericon\Generated\Models\ContactResource;
use Sphericon\Generated\Models\UpdateContactInput;

final class Client
{
    public function __construct(public readonly ApiClient $api)
    {
    }

    /**
     * @param array<string, mixed> $guzzleConfig options of the Guzzle client (a proxy, a timeout, a handler);
     *                                           the Sphericon-Version header is kept whatever its `headers` hold
     */
    public static function connect(string $baseUrl, string $token, array $guzzleConfig = []): self
    {
        $origin = new Uri($baseUrl);
        if ($origin->getHost() === '' || !in_array($origin->getScheme(), ['http', 'https'], true)) {
            throw new \InvalidArgumentException('An absolute HTTP(S) API URL is required.');
        }
        // The API version this SDK was generated against, the contract's latest: sent on every request.
        $versions = array_values((new \ReflectionClass(ApiVersion::class))->getConstants());
        $guzzleConfig['headers'] = array_merge($guzzleConfig['headers'] ?? [], ['Sphericon-Version' => end($versions)]);
        $http = KiotaClientFactory::createWithConfig($guzzleConfig);
        $adapter = new GuzzleRequestAdapter(new WorkspaceToken($origin, $token), null, null, $http);
        $adapter->setBaseUrl(rtrim($baseUrl, '/'));

        return new self(new ApiClient($adapter));
    }

    /** @return Generator<int, ContactResource> */
    public function contacts(int $limit = 25): Generator
    {
        $contacts = $this->api->contacts();
        $cursor = null;
        do {
            $query = ListContacts::createQueryParameters(cursor: $cursor, limit: $limit);
            $result = $contacts->get(new ListContacts(queryParameters: $query))->wait();
            foreach ($result->getItems() as $contact) {
                yield $contact;
            }
            // The next page's cursor, or null on the last page.
            $cursor = $result->getNextCursor()?->getString();
        } while ($cursor !== null);
    }

    /**
     * Applies a JSON Merge Patch to a Contact. $etag is the ETag of the Contact as you last read it
     * (its revision in double quotes, such as `"7"`): the update is refused with 412 when the
     * Contact has moved since.
     */
    public function updateContact(string $id, UpdateContactInput $input, string $etag): ContactResource
    {
        $configuration = new WithContactItemRequestBuilderPatchRequestConfiguration(['If-Match' => $etag]);

        return $this->api->contacts()->byContactId($id)->patch($input, $configuration)->wait();
    }
}
