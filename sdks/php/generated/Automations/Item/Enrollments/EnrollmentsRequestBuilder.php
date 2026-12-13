<?php

namespace Sphericon\Generated\Automations\Item\Enrollments;

use Exception;
use Http\Promise\Promise;
use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\HttpMethod;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Microsoft\Kiota\Abstractions\RequestInformation;
use Sphericon\Generated\Automations\Item\Enrollments\Item\WithEnrollmentItemRequestBuilder;
use Sphericon\Generated\Models\EnrollmentList;
use Sphericon\Generated\Models\ProblemDetails;

/**
 * Builds and executes requests for operations under /automations/{automation-id}/enrollments
*/
class EnrollmentsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.automations.item.enrollments.item collection
     * @param string $enrollmentId The id of the Enrollment to read
     * @return WithEnrollmentItemRequestBuilder
    */
    public function byEnrollmentId(string $enrollmentId): WithEnrollmentItemRequestBuilder {
        $urlTplParams = $this->pathParameters;
        $urlTplParams['enrollmentId'] = $enrollmentId;
        return new WithEnrollmentItemRequestBuilder($urlTplParams, $this->requestAdapter);
    }

    /**
     * Instantiates a new EnrollmentsRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/automations/{automation%2Did}/enrollments{?cursor,limit,progressState}');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

    /**
     * List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
     * @param EnrollmentsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return Promise<EnrollmentList|null>
     * @throws Exception
    */
    public function get(?EnrollmentsRequestBuilderGetRequestConfiguration $requestConfiguration = null): Promise {
        $requestInfo = $this->toGetRequestInformation($requestConfiguration);
        $errorMappings = [
                'XXX' => [ProblemDetails::class, 'createFromDiscriminatorValue'],
        ];
        return $this->requestAdapter->sendAsync($requestInfo, [EnrollmentList::class, 'createFromDiscriminatorValue'], $errorMappings);
    }

    /**
     * List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
     * @param EnrollmentsRequestBuilderGetRequestConfiguration|null $requestConfiguration Configuration for the request such as headers, query parameters, and middleware options.
     * @return RequestInformation
    */
    public function toGetRequestInformation(?EnrollmentsRequestBuilderGetRequestConfiguration $requestConfiguration = null): RequestInformation {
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
     * Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
     * @param string $rawUrl The raw URL to use for the request builder.
     * @return EnrollmentsRequestBuilder
    */
    public function withUrl(string $rawUrl): EnrollmentsRequestBuilder {
        return new EnrollmentsRequestBuilder($rawUrl, $this->requestAdapter);
    }

}
