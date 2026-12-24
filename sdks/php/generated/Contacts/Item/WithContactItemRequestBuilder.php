<?php

namespace Sphericon\Generated\Contacts\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Contacts\Item\ConfirmationRequests\ConfirmationRequestsRequestBuilder;
use Sphericon\Generated\Contacts\Item\Consent\ConsentRequestBuilder;
use Sphericon\Generated\Contacts\Item\DataExports\DataExportsRequestBuilder;
use Sphericon\Generated\Contacts\Item\Messages\MessagesRequestBuilder;
use Sphericon\Generated\Contacts\Item\Tags\TagsRequestBuilder;
use Sphericon\Generated\Contacts\Item\TelegramStartLinks\TelegramStartLinksRequestBuilder;
use Sphericon\Generated\Models\ContactResource;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\UpdateContactInput;

/**
 * Builds and executes requests for operations under /contacts/{contactId}
*/
class WithContactItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The confirmationRequests property
    */
    public function confirmationRequests(): ConfirmationRequestsRequestBuilder {
        return new ConfirmationRequestsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The consent property
    */
    public function consent(): ConsentRequestBuilder {
        return new ConsentRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The dataExports property
    */
    public function dataExports(): DataExportsRequestBuilder {
        return new DataExportsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The messages property
    */
    public function messages(): MessagesRequestBuilder {
        return new MessagesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The tags property
    */
    public function tags(): TagsRequestBuilder {
        return new TagsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The telegramStartLinks property
    */
    public function telegramStartLinks(): TelegramStartLinksRequestBuilder {
        return new TelegramStartLinksRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithContactItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/{contactId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Erase a contact (GDPR Art. 17): its personal data is removed, delivery records are anonymized and its opt-outs survive. Requires the contacts:erase scope.
     * @param WithContactItemRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<void|null>
     * @throws Exception
    */
    public function delete(?WithContactItemRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toDeleteRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendNoContentAsync($requestInfo, $errorMappings);
    }

    /**
     * Read a Contact by its id. The answer's `ETag` is its Revision
     * @param WithContactItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ContactResource|null>
     * @throws Exception
    */
    public function get(?WithContactItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ContactResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Update a Contact by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision
     * @param UpdateContactInput $body Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keepsits value and `null` clears it. The Contact's Revision is the request's `If-Match`, not a field.
     * @param WithContactItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ContactResource|null>
     * @throws Exception
    */
    public function patch(UpdateContactInput $body, ?WithContactItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPatchRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '412' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '428' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ContactResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Erase a contact (GDPR Art. 17): its personal data is removed, delivery records are anonymized and its opt-outs survive. Requires the contacts:erase scope.
     * @param WithContactItemRequestBuilderDeleteRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toDeleteRequestInformation(?WithContactItemRequestBuilderDeleteRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::DELETE;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/problem+json");
        return $requestInfo;
    }

    /**
     * Read a Contact by its id. The answer's `ETag` is its Revision
     * @param WithContactItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WithContactItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Update a Contact by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. Requires `If-Match`. The answer's `ETag` is the new Revision
     * @param UpdateContactInput $body Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keepsits value and `null` clears it. The Contact's Revision is the request's `If-Match`, not a field.
     * @param WithContactItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPatchRequestInformation(UpdateContactInput $body, ?WithContactItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::PATCH;
        if ($requestConfiguration !== null) {
            $requestInfo->addHeaders($requestConfiguration->headers);
            $requestInfo->addRequestOptions(...$requestConfiguration->options);
        }
        $requestInfo->tryAddHeader('Accept', "application/json");
        $requestInfo->setContentFromParsable($this->requestAdapter, "application/merge-patch+json", $body);
        return $requestInfo;
    }

    /**
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return WithContactItemRequestBuilder
    */
    public function withUrl(string $rawUrl): WithContactItemRequestBuilder {
        return new WithContactItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
