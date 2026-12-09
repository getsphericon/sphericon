<?php

namespace Sphericon\Generated\Automations\Item\Revert;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\AutomationResource;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\RevisionInput;

/**
 * Builds and executes requests for operations under /automations/{automation-id}/revert
*/
class RevertRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new RevertRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/automations/{automation%2Did}/revert');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
     * @param RevisionInput $body The body of an editor's operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
     * @param RevertRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AutomationResource|null>
     * @throws Exception
    */
    public function post(RevisionInput $body, ?RevertRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AutomationResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Drop the draft: the live version is again the latest. 409 when there is no draft or nothing is live, or when the automation is archived. Needs the automations:write scope.
     * @param RevisionInput $body The body of an editor's operation on stored content (Publish, Revert): the revision of what theeditor shows (ADR 0119)
     * @param RevertRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(RevisionInput $body, ?RevertRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return RevertRequestBuilder
    */
    public function withUrl(string $rawUrl): RevertRequestBuilder {
        return new RevertRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
