<?php

namespace Sphericon\Generated\WebhookAttempts;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\WebhookAttempts\Item\WithWebhookAttemptItemRequestBuilder;

/**
 * Builds and executes requests for operations under /webhook-attempts
*/
class WebhookAttemptsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.webhookAttempts.item collection
     * @param string $webhookAttemptId Unique identifier
     * @return WithWebhookAttemptItemRequestBuilder
    */
    public function byWebhookAttemptId(string $webhookAttemptId): WithWebhookAttemptItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['webhookAttemptId'] = $webhookAttemptId;
        return new WithWebhookAttemptItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new WebhookAttemptsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/webhook-attempts');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
