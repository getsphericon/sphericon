<?php

namespace Sphericon\Generated\Contacts\Item\ConfirmationRequests;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ConfirmationRequestResult;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /contacts/{contactId}/confirmation-requests
*/
class ConfirmationRequestsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Instantiates a new ConfirmationRequestsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/contacts/{contactId}/confirmation-requests');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it issent by a job through the Workspace's confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
     * @param ConfirmationRequestsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<ConfirmationRequestResult|null>
     * @throws Exception
    */
    public function post(?ConfirmationRequestsRequestBuilderPostRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPostRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [ConfirmationRequestResult::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Ask for a double opt-in confirmation email to the contact's email address (ADR 0013): it issent by a job through the Workspace's confirmation email, whose link records a Confirmation withprovenance `double_opt_in` when the person presses Confirm. An address that already holds aConfirmation gets no mail and the outcome is `alreadyConfirmed`; the answer is a 200 either way, with the outcome `sent` when the email is on its way. 409 `confirmation_email_required`while the Workspace has no confirmation email set up; 409 when the address opted out ofeverything or is suppressed, naming which: soliciting a person who left is itself a violation,and only the person returns, through a form or the Preference page. 400 when the contact has noemail address. At most 3 confirmation emails reach an address in 24 hours, whoever asks: afourth is a 429 with `Retry-After`, and so is one past the higher cap the Instance keeps for anaddress across all its Workspaces. It works whether or not the Workspace requires confirmedopt-in. Send-class: needs the confirmations:send scope, and mcp:send over MCP.
     * @param ConfirmationRequestsRequestBuilderPostRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPostRequestInformation(?ConfirmationRequestsRequestBuilderPostRequestConfiguration $requestConfiguration = null): RequestInformation {
        $requestInfo = new RequestInformation();
        $requestInfo->urlTemplate = $this->urlTemplate;
        $requestInfo->pathParameters = $this->pathParameters;
        $requestInfo->httpMethod = HttpMethod::POST;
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
     * @return ConfirmationRequestsRequestBuilder
    */
    public function withUrl(string $rawUrl): ConfirmationRequestsRequestBuilder {
        return new ConfirmationRequestsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
