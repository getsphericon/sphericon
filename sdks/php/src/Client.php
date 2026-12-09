<?php

declare(strict_types=1);

namespace Sphericon;

use Generator;
use GuzzleHttp\Psr7\Uri;
use Microsoft\Kiota\Http\GuzzleRequestAdapter;
use Sphericon\Generated\ApiClient;
use Sphericon\Generated\Contacts\ContactsRequestBuilderGetRequestConfiguration as ListContacts;
use Sphericon\Generated\Models\ContactResource;
use Sphericon\Generated\Models\UpdateContactInput;

final class Client
{
    public function __construct(public readonly ApiClient $api)
    {
    }

    public static function connect(string $baseUrl, string $token): self
    {
        $origin = new Uri($baseUrl);
        if ($origin->getHost() === '' || !in_array($origin->getScheme(), ['http', 'https'], true)) {
            throw new \InvalidArgumentException('An absolute HTTP(S) API URL is required.');
        }
        $adapter = new GuzzleRequestAdapter(new WorkspaceToken($origin, $token));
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

    public function updateContact(string $id, UpdateContactInput $input): ContactResource
    {
        return $this->api->contacts()->byContactId($id)->put($input)->wait();
    }
}
