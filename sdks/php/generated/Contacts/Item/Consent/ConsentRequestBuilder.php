<?php

namespace Sphericon\Generated\Contacts\Item\Consent;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ContactConsent;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /contacts/{contactId}/consent
*/
class ConsentRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ConsentRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/{contactId}/consent');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read a contact's consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
     * @param ConsentRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ContactConsent|null>
     * @throws Exception
    */
    public function get(?ConsentRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ContactConsent::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read a contact's consent on every Channel it has a Destination on: its email address, itsphone, and on Telegram the chat that fares best. Per Channel: the Channel state as a Broadcastmeets it, the Confirmation (when and how the Destination consented, with the wording, sourceand brand an import or the API brought), the Suppression that stands, every opt-out thatstands (the Sending source, when, how the person stopped, and the Broadcast or Automation ofthe message whose link or button they used), and the Engagement tracking consent of eachDestination. An opt-out of one Automation is listed though the state reads `may_receive`. EachChannel also gives the Consent history of every Destination whose consent facts are kept, theones the contact no longer holds (an email address an update replaced) included, in time order;a Channel the contact has no Destination on now but had one reads `none` with its history alone.Read this before recording an opt-out, so as not to record one that already stands.
     * @param ConsentRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?ConsentRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::GET;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return ConsentRequestBuilder
    */
    public function withUrl(string $rawUrl): ConsentRequestBuilder {
        return new ConsentRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
