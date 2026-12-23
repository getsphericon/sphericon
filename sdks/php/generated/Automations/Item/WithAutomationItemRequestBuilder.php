<?php

namespace Sphericon\Generated\Automations\Item;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Automations\Item\Archive\ArchiveRequestBuilder;
use Sphericon\Generated\Automations\Item\Deactivate\DeactivateRequestBuilder;
use Sphericon\Generated\Automations\Item\Enrollments\EnrollmentsRequestBuilder;
use Sphericon\Generated\Automations\Item\PathPreview\PathPreviewRequestBuilder;
use Sphericon\Generated\Automations\Item\Publish\PublishRequestBuilder;
use Sphericon\Generated\Automations\Item\Report\ReportRequestBuilder;
use Sphericon\Generated\Automations\Item\Revert\RevertRequestBuilder;
use Sphericon\Generated\Automations\Item\Review\ReviewRequestBuilder;
use Sphericon\Generated\Automations\Item\SkippedEntries\SkippedEntriesRequestBuilder;
use Sphericon\Generated\Automations\Item\Unarchive\UnarchiveRequestBuilder;
use Sphericon\Generated\Models\AutomationResource;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\UpdateAutomationInput;

/**
 * Builds and executes requests for operations under /automations/{automationId}
*/
class WithAutomationItemRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The archive property
    */
    public function archive(): ArchiveRequestBuilder {
        return new ArchiveRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The deactivate property
    */
    public function deactivate(): DeactivateRequestBuilder {
        return new DeactivateRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The enrollments property
    */
    public function enrollments(): EnrollmentsRequestBuilder {
        return new EnrollmentsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The pathPreview property
    */
    public function pathPreview(): PathPreviewRequestBuilder {
        return new PathPreviewRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The publish property
    */
    public function publish(): PublishRequestBuilder {
        return new PublishRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The report property
    */
    public function report(): ReportRequestBuilder {
        return new ReportRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The revert property
    */
    public function revert(): RevertRequestBuilder {
        return new RevertRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The review property
    */
    public function review(): ReviewRequestBuilder {
        return new ReviewRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The skippedEntries property
    */
    public function skippedEntries(): SkippedEntriesRequestBuilder {
        return new SkippedEntriesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The unarchive property
    */
    public function unarchive(): UnarchiveRequestBuilder {
        return new UnarchiveRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new WithAutomationItemRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/automations/{automationId}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read an Automation by its id. The answer's `ETag` is its Revision
     * @param WithAutomationItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AutomationResource|null>
     * @throws Exception
    */
    public function get(?WithAutomationItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AutomationResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
     * @param UpdateAutomationInput $body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
     * @param WithAutomationItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<AutomationResource|null>
     * @throws Exception
    */
    public function patch(UpdateAutomationInput $body, ?WithAutomationItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPatchRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '412' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '428' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [AutomationResource::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read an Automation by its id. The answer's `ETag` is its Revision
     * @param WithAutomationItemRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?WithAutomationItemRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Update an automation: its name, and its definition written to the draft. 409 when the automation is archived. Needs the automations:write scope.
     * @param UpdateAutomationInput $body Request body for updating an automation. The name changes at once; the trigger, exit andgoal events and the steps write the draft (ADR 0065): omitted fields keep the draft's, else the liveversion's, and only publishing makes the draft live.
     * @param WithAutomationItemRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPatchRequestInformation(UpdateAutomationInput $body, ?WithAutomationItemRequestBuilderPatchRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return WithAutomationItemRequestBuilder
    */
    public function withUrl(string $rawUrl): WithAutomationItemRequestBuilder {
        return new WithAutomationItemRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
