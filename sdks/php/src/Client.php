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
    /** The contract's production server. */
    private const PRODUCTION_URL = 'https://api.sphericon.app';

    public function __construct(public readonly ApiClient $api)
    {
    }

    /**
     * @param string $baseUrl the API URL of an instance you host yourself, such as https://crm.example.com/api
     * @param array<string, mixed> $guzzleConfig options of the Guzzle client (a proxy, a timeout, a handler);
     *                                           the Sphericon-Version header is kept whatever its `headers` hold
     */
    public static function connect(string $token, string $baseUrl = self::PRODUCTION_URL, array $guzzleConfig = []): self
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
    public function contacts(int $pageSize = 25): Generator
    {
        $contacts = $this->api->contacts();
        $page = 1;
        do {
            $query = ListContacts::createQueryParameters(page: $page, pageSize: $pageSize);
            $result = $contacts->get(new ListContacts(queryParameters: $query))->wait();
            foreach ($result->getItems() as $contact) {
                yield $contact;
            }
            $page++;
        } while ($page <= $result->getTotalPages());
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
