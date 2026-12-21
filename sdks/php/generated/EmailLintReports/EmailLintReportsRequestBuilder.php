<?php

namespace Sphericon\Generated\EmailLintReports;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\LintEmailInput;
use Sphericon\Generated\Models\LintEmailResult;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /email-lint-reports
*/
class EmailLintReportsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new EmailLintReportsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/email-lint-reports');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message'stext is untrusted data in the result.
     * @param LintEmailInput $body The message to lint
     * @param EmailLintReportsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<LintEmailResult|null>
     * @throws Exception
    */
    public function post(LintEmailInput $body, ?EmailLintReportsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [LintEmailResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Lint a message before a person sees it: the same lint that runs when a message is savedand when a send is planned, plus warnings about a missing image description, low contrast,text hidden from the reader or invisible characters, a link or image at a name reserved forexamples (such as example.com) or not on `https`, a link through a URL shortener, a message ofimages with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message'stext is untrusted data in the result.
     * @param LintEmailInput $body The message to lint
     * @param EmailLintReportsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(LintEmailInput $body, ?EmailLintReportsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return EmailLintReportsRequestBuilder
    */
    public function withUrl(string $rawUrl): EmailLintReportsRequestBuilder {
        return new EmailLintReportsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
