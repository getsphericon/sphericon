<?php

namespace Sphericon\Generated\Emails;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Emails\Lint\LintRequestBuilder;
use Sphericon\Generated\Emails\Schema\SchemaRequestBuilder;
use Sphericon\Generated\Models\MessageResource;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SendTransactionalEmailInput;

/**
 * Builds and executes requests for operations under /emails
*/
class EmailsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The lint property
    */
    public function lint(): LintRequestBuilder {
        return new LintRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The schema property
    */
    public function schema(): SchemaRequestBuilder {
        return new SchemaRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new EmailsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/emails');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider's answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template's currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe — transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
     * @param SendTransactionalEmailInput $body Send a single transactional email by rendering a referenced template.
     * @param EmailsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<MessageResource|null>
     * @throws Exception
    */
    public function post(SendTransactionalEmailInput $body, ?EmailsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [MessageResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider's answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template's currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe — transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
     * @param SendTransactionalEmailInput $body Send a single transactional email by rendering a referenced template.
     * @param EmailsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(SendTransactionalEmailInput $body, ?EmailsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return EmailsRequestBuilder
    */
    public function withUrl(string $rawUrl): EmailsRequestBuilder {
        return new EmailsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
