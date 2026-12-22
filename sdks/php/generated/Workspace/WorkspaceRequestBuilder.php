<?php

namespace Sphericon\Generated\Workspace;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\WorkspaceResource;
use Sphericon\Generated\Workspace\ControlGroupReport\ControlGroupReportRequestBuilder;
use Sphericon\Generated\Workspace\SendingRules\SendingRulesRequestBuilder;

/**
 * Builds and executes requests for operations under /workspace
*/
class WorkspaceRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The controlGroupReport property
    */
    public function controlGroupReport(): ControlGroupReportRequestBuilder {
        return new ControlGroupReportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The sendingRules property
    */
    public function sendingRules(): SendingRulesRequestBuilder {
        return new SendingRulesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WorkspaceRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/workspace');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone and Send cap. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read `consentStatementRequired` too: while true, marketing email is refused until aperson states the Consent statement in the console. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read-only: nooperation changes the Send cap, the postal address, confirmed opt-in or the Engagement trackingdefault.
     * @param WorkspaceRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<WorkspaceResource|null>
     * @throws Exception
    */
    public function get(?WorkspaceRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [WorkspaceResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read the Workspace the token acts in: its name, postal address, confirmed opt-in, Engagement tracking default, Link identity token settings, time zone and Send cap. Readthe postal address before arming marketing email: an empty one refuses it, and only a personcan set it. Read `consentStatementRequired` too: while true, marketing email is refused until aperson states the Consent statement in the console. Read the Send cap to explain a slow send or to plan one: a send larger than whatremains of it in the last 24 hours goes out over more than a day. Read confirmed opt-in to knowwhether a Contact needs a Confirmation before email reaches it. Read the Engagement trackingdefault to know whether a Destination with no consent recorded is tracked. Read-only: nooperation changes the Send cap, the postal address, confirmed opt-in or the Engagement trackingdefault.
     * @param WorkspaceRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WorkspaceRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return WorkspaceRequestBuilder
    */
    public function withUrl(string $rawUrl): WorkspaceRequestBuilder {
        return new WorkspaceRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
