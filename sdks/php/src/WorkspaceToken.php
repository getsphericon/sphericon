<?php

declare(strict_types=1);

namespace Sphericon;

use GuzzleHttp\Psr7\Uri;
use GuzzleHttp\Psr7\UriComparator;
use Http\Promise\FulfilledPromise;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\Authentication\AuthenticationProvider;
use Microsoft\Kiota\Abstractions\RequestInformation;

/** @internal */
final class WorkspaceToken implements AuthenticationProvider
{
    public function __construct(private readonly Uri $instance, private readonly string $token)
    {
    }

    public function authenticateRequest(RequestInformation $request, array $additionalAuthenticationContext = []): Promise
    {
        $target = new Uri($request->getUri());
        if (UriComparator::isCrossOrigin($this->instance, $target)) {
            throw new \InvalidArgumentException('The API request must target the configured instance.');
        }
        $request->getHeaders()->add('Authorization', 'Bearer ' . $this->token);

        return new FulfilledPromise($request);
    }
}
