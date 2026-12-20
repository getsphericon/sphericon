<?php

namespace Sphericon\Generated\Enrollments;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\Enrollments\Item\WithEnrollmentItemRequestBuilder;

/**
 * Builds and executes requests for operations under /enrollments
*/
class EnrollmentsRequestBuilder extends BaseRequestBuilder 
{
    /**
     * Gets an item from the Sphericon/Generated.enrollments.item collection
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
        parent::__construct($requestAdapter, [], '{+baseurl}/enrollments');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
