<?php

declare(strict_types=1);

use GuzzleHttp\Client as HttpClient;
use GuzzleHttp\Handler\MockHandler;
use GuzzleHttp\HandlerStack;
use GuzzleHttp\Middleware;
use GuzzleHttp\Psr7\Response;
use GuzzleHttp\Psr7\Uri;
use Microsoft\Kiota\Http\GuzzleRequestAdapter;
use Sphericon\Client;
use Sphericon\Generated\ApiClient;
use Sphericon\Generated\Models\UpdateContactInput;
use Sphericon\WorkspaceToken;

require __DIR__ . '/../vendor/autoload.php';

function expect(mixed $actual, mixed $expected): void
{
    if ($actual !== $expected) {
        throw new RuntimeException('Unexpected value: ' . var_export($actual, true));
    }
}

function jsonResponse(array $body): Response
{
    return new Response(200, ['Content-Type' => 'application/json'], json_encode($body, JSON_THROW_ON_ERROR));
}

$first = ['id' => '101', 'revision' => 7];
$second = ['id' => '202', 'revision' => 3];
$transport = HandlerStack::create(new MockHandler([
    jsonResponse(['items' => [$first], 'totalItems' => 2, 'totalPages' => 2]),
    jsonResponse(['items' => [$second], 'totalItems' => 2, 'totalPages' => 2]),
    jsonResponse(['id' => '101', 'firstName' => null, 'revision' => 8]),
]));
$requests = [];
$transport->push(Middleware::history($requests));
$base = 'https://example.test/api';
$auth = new WorkspaceToken(new Uri($base), 'test-token');
$adapter = new GuzzleRequestAdapter($auth, guzzleClient: new HttpClient(['handler' => $transport]));
$adapter->setBaseUrl($base);
$client = new Client(new ApiClient($adapter));

$contacts = iterator_to_array($client->contacts(pageSize: 1));
$ids = array_map(fn ($contact) => $contact->getId(), $contacts);
expect($ids, ['101', '202']);

$patch = new UpdateContactInput();
$patch->setFirstName(null);
$updated = $client->updateContact('101', $patch, '"7"');
expect($updated->getId(), '101');
expect($updated->getRevision(), 8);

$actual = [];
foreach ($requests as $entry) {
    $request = $entry['request'];
    expect($request->getHeaderLine('Authorization'), 'Bearer test-token');
    $actual[] = [$request->getMethod(), (string) $request->getUri()];
}
expect($actual, [
    ['GET', $base . '/contacts?page=1&pageSize=1'],
    ['GET', $base . '/contacts?page=2&pageSize=1'],
    ['PATCH', $base . '/contacts/101'],
]);
$body = json_decode((string) $requests[2]['request']->getBody(), true, flags: JSON_THROW_ON_ERROR);
ksort($body);
expect($body, ['firstName' => null]);
expect($requests[2]['request']->getHeaderLine('If-Match'), '"7"');
