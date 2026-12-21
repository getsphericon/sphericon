<?php

namespace Sphericon\Generated\UnsubscribeLifts;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CreateUnsubscribeInput;
use Sphericon\Generated\Models\LiftUnsubscribeResult;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /unsubscribe-lifts
*/
class UnsubscribeLiftsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new UnsubscribeLiftsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/unsubscribe-lifts');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast's unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
     * @param CreateUnsubscribeInput $body Request body for recording an unsubscribe
     * @param UnsubscribeLiftsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<LiftUnsubscribeResult|null>
     * @throws Exception
    */
    public function post(CreateUnsubscribeInput $body, ?UnsubscribeLiftsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [LiftUnsubscribeResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Lift the email opt-out you recorded (ADR 0270), for the box a person ticks again in your ownaccount page. The body names the Channel (`email` only), the address and the Sending source(`broadcasts` if omitted). The lift only applies to that source. For example, lifting`broadcasts` leaves an `everything` opt-out standing. It lifts an opt-out whose `via` is `api` only: one with another `via` is a 409`unsubscribe_not_liftable` whose `via` says how the person stopped. None standing is a successthat lifted nothing (`lifted` false), so a retry is safe. It lifts no Suppression and records noConfirmation: a Workspace that requires confirmed opt-in still needs one for an address that lefteverything. It publishes `email.resubscribed` with the `via` `api`, enrolls nobody and leaves aBroadcast's unsubscribe count as it was. The lift takes the place of the opt-out in the order ofconsent observations (ADR 0154) at the time of the call. It is not an MCP tool.
     * @param CreateUnsubscribeInput $body Request body for recording an unsubscribe
     * @param UnsubscribeLiftsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateUnsubscribeInput $body, ?UnsubscribeLiftsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return UnsubscribeLiftsRequestBuilder
    */
    public function withUrl(string $rawUrl): UnsubscribeLiftsRequestBuilder {
        return new UnsubscribeLiftsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
