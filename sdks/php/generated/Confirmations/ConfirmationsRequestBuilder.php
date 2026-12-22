<?php

namespace Sphericon\Generated\Confirmations;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Confirmations\Item\WithConfirmationItemRequestBuilder;
use Sphericon\Generated\Models\ConfirmationPage;
use Sphericon\Generated\Models\ConfirmationResource;
use Sphericon\Generated\Models\CreateConfirmationInput;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /confirmations
*/
class ConfirmationsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.confirmations.item collection
     * @param string $confirmationId Unique identifier
     * @return WithConfirmationItemRequestBuilder
    */
    public function byConfirmationId(string $confirmationId): WithConfirmationItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['confirmationId'] = $confirmationId;
        return new WithConfirmationItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new ConfirmationsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/confirmations{?page,pageSize}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List the Confirmations, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param ConfirmationsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ConfirmationPage|null>
     * @throws Exception
    */
    public function get(?ConfirmationsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ConfirmationPage::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`email.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
     * @param CreateConfirmationInput $body Request body for recording consent collected outside sphericon
     * @param ConfirmationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ConfirmationResource|null>
     * @throws Exception
    */
    public function post(CreateConfirmationInput $body, ?ConfirmationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ConfirmationResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List the Confirmations, a page at a time. The list has no address filter: an address is looked up with `POST /destination-lookups`.
     * @param ConfirmationsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?ConfirmationsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::GET;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            if ($requestConfiguration->queryParameters !== null) {
                $requestInfo->setQueryParameters($requestConfiguration->queryParameters);
            }
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        return $requestInfo;
    }

    /**
     * Record consent an email address or a phone number gave outside sphericon (a form of your own,a verification service), as an `imported` confirmation with its evidence: the wording shown,where it was collected and the brand. The evidence is kept in the immutable`email.confirmed` or `sms.confirmed` event. A destination already confirmed keeps itsconfirmation unless the new one is stronger, so the answer is the confirmation that stands.It does not lift an opt-out: only the person can, by a confirmation link or by texting START.Consent given before the destination last withdrew it changes nothing and is refused with aconflict.
     * @param CreateConfirmationInput $body Request body for recording consent collected outside sphericon
     * @param ConfirmationsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreateConfirmationInput $body, ?ConfirmationsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return ConfirmationsRequestBuilder
    */
    public function withUrl(string $rawUrl): ConfirmationsRequestBuilder {
        return new ConfirmationsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
