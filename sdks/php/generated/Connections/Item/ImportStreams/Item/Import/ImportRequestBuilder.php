<?php

namespace Sphericon\Generated\Connections\Item\ImportStreams\Item\Import;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Connections\Item\ImportStreams\Item\Import\Pause\PauseRequestBuilder;
use Sphericon\Generated\Connections\Item\ImportStreams\Item\Import\Previews\PreviewsRequestBuilder;
use Sphericon\Generated\Connections\Item\ImportStreams\Item\Import\Resume\ResumeRequestBuilder;
use Sphericon\Generated\Connections\Item\ImportStreams\Item\Import\Start\StartRequestBuilder;
use Sphericon\Generated\Models\ProblemDetails;
use Sphericon\Generated\Models\SetStreamImportInput;
use Sphericon\Generated\Models\StreamImport;

/**
 * Builds and executes requests for operations under /connections/{connectionId}/import-streams/{streamId}/import
*/
class ImportRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The pause property
    */
    public function pause(): PauseRequestBuilder {
        return new PauseRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The previews property
    */
    public function previews(): PreviewsRequestBuilder {
        return new PreviewsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The resume property
    */
    public function resume(): ResumeRequestBuilder {
        return new ResumeRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The start property
    */
    public function start(): StartRequestBuilder {
        return new StartRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new ImportRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/connections/{connectionId}/import-streams/{streamId}/import');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * Read the saved configuration of an import and the progress of its run, whoever started it. A stream of customers also takes `contacts:import` and a stream of Events `events:write`; a stream the Provider no longer offers takes both.
     * @param ImportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<StreamImport|null>
     * @throws Exception
    */
    public function get(?ImportRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [StreamImport::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Save what the import reads. Changed settings stop a run and forget its position. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
     * @param SetStreamImportInput $body The request body
     * @param ImportRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<StreamImport|null>
     * @throws Exception
    */
    public function patch(SetStreamImportInput $body, ?ImportRequestBuilderPatchRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toPatchRequestInformation($body, $requestConfiguration);
        $errorMappings = [
                '429' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [StreamImport::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * Read the saved configuration of an import and the progress of its run, whoever started it. A stream of customers also takes `contacts:import` and a stream of Events `events:write`; a stream the Provider no longer offers takes both.
     * @param ImportRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?ImportRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Save what the import reads. Changed settings stop a run and forget its position. A stream of customers also takes `contacts:import` and a stream of Events `events:write`.
     * @param SetStreamImportInput $body The request body
     * @param ImportRequestBuilderPatchRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toPatchRequestInformation(SetStreamImportInput $body, ?ImportRequestBuilderPatchRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * @return ImportRequestBuilder
    */
    public function withUrl(string $rawUrl): ImportRequestBuilder {
        return new ImportRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
