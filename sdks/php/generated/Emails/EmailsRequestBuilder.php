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
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SendTransactionalEmailInput;
use Sphericon\Generated\Models\SendTransactionalEmailResponse;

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
     * Send a transactional email. The referenced Template's current content isrendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination returns status `suppressed`) butnot marketing Unsubscribe — transactional mail carries no sending source.Supply an `Idempotency-Key` to make retries safe: a repeated key replays theoriginal result without sending a second email, a key whose first requestis still in flight returns 409, and a key repeated with a different request(another template, destination, variables or tracking) returns 422.
     * @param SendTransactionalEmailInput $body Send a single transactional email by rendering a referenced template.
     * @param EmailsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<SendTransactionalEmailResponse|null>
     * @throws Exception
    */
    public function post(SendTransactionalEmailInput $body, ?EmailsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [SendTransactionalEmailResponse::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Send a transactional email. The referenced Template's current content isrendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination returns status `suppressed`) butnot marketing Unsubscribe — transactional mail carries no sending source.Supply an `Idempotency-Key` to make retries safe: a repeated key replays theoriginal result without sending a second email, a key whose first requestis still in flight returns 409, and a key repeated with a different request(another template, destination, variables or tracking) returns 422.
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
