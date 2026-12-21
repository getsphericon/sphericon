<?php

namespace Sphericon\Generated\PreferenceLinks;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\CreatePreferenceLinkInput;
use Sphericon\Generated\Models\PreferenceLinkResource;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /preference-links
*/
class PreferenceLinksRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new PreferenceLinksRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/preference-links');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Make a link to the Preference page of an email address, for the "Email settings" button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
     * @param CreatePreferenceLinkInput $body Request body for a link to a person's Preference page: the address travels in the body, never in a URL
     * @param PreferenceLinksRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<PreferenceLinkResource|null>
     * @throws Exception
    */
    public function post(CreatePreferenceLinkInput $body, ?PreferenceLinksRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [PreferenceLinkResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Make a link to the Preference page of an email address, for the "Email settings" button of yourown product (ADR 0278). It is valid for 24 hours. The page it opens lists what the addressreceives and lets the person leave a Sending source at once, with the `via` `link` and nomessage credited. It never widens: a return to a source, or from everything, sends the freshlink to the address first, as from a message older than 7 days, and the person finishes there.After 24 hours the link opens the page for an invalid link, which says to ask for a new onewhere the person came from. The answer is the same whether or not a Contact holds the address,and nothing is recorded. The address is never in the URL, and the link carries it sealed. It isnot an MCP tool.
     * @param CreatePreferenceLinkInput $body Request body for a link to a person's Preference page: the address travels in the body, never in a URL
     * @param PreferenceLinksRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(CreatePreferenceLinkInput $body, ?PreferenceLinksRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return PreferenceLinksRequestBuilder
    */
    public function withUrl(string $rawUrl): PreferenceLinksRequestBuilder {
        return new PreferenceLinksRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
