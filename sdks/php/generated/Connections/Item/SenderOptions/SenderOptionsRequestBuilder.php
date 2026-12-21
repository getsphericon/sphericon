<?php

namespace Sphericon\Generated\Connections\Item\SenderOptions;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ConnectionOptionsInput;
use Sphericon\Generated\Models\ConnectionOptionsPage;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/sender-options
*/
class SenderOptionsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new SenderOptionsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/sender-options');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read the sender choices authorized for this Connection and the selected use settings.
     * @param ConnectionOptionsInput $body Search the available sender resources on this account.
     * @param SenderOptionsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ConnectionOptionsPage|null>
     * @throws Exception
    */
    public function post(ConnectionOptionsInput $body, ?SenderOptionsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ConnectionOptionsPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read the sender choices authorized for this Connection and the selected use settings.
     * @param ConnectionOptionsInput $body Search the available sender resources on this account.
     * @param SenderOptionsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(ConnectionOptionsInput $body, ?SenderOptionsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return SenderOptionsRequestBuilder
    */
    public function withUrl(string $rawUrl): SenderOptionsRequestBuilder {
        return new SenderOptionsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
