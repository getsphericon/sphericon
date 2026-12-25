<?php

declare(strict_types=1);

use GuzzleHttp\Handler\MockHandler;
use GuzzleHttp\HandlerStack;
use GuzzleHttp\Middleware;
use GuzzleHttp\Psr7\Response;
use Sphericon\Client;
use Sphericon\Generated\Models\ApiVersion;

require __DIR__ . '/../vendor/autoload.php';

function expect(mixed $actual, mixed $expected): void
{
    if ($actual !== $expected) {
        throw new RuntimeException('Unexpected value: ' . var_export($actual, true));
    }
}

// Every request of a connected client names the API version the SDK was generated against, also
// with a Guzzle configuration of the caller's own.
$sent = [];
$stack = HandlerStack::create(new MockHandler([new Response(200, ['Content-Type' => 'application/json'], '{}')]));
$stack->push(Middleware::history($sent));
$client = Client::connect('test-token', 'https://example.test/api', ['handler' => $stack, 'headers' => ['X-Own' => 'yes']]);
try {
    $client->api->me()->get()->wait();
} catch (Throwable) {
    // The answer is no matter: only the request is read.
}
$versions = array_values((new ReflectionClass(ApiVersion::class))->getConstants());
expect(count($sent), 1);
expect($sent[0]['request']->getHeaderLine('Sphericon-Version'), end($versions));
expect($sent[0]['request']->getHeaderLine('X-Own'), 'yes');
expect($sent[0]['request']->getHeaderLine('Authorization'), 'Bearer test-token');

// Without an address a client calls the production API; with one, that instance alone.
$url = static fn (Client $client): string => $client->api->me()->toGetRequestInformation()->getUri();
expect($url(Client::connect('test-token')), 'https://api.sphericon.app/me');
expect($url(Client::connect('test-token', 'https://crm.example.com/api/')), 'https://crm.example.com/api/me');
