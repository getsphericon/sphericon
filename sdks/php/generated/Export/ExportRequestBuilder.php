<?php

namespace Sphericon\Generated\Export;

use Microsoft\Kiota\Abstractions\BaseRequestBuilder;
use Microsoft\Kiota\Abstractions\RequestAdapter;
use Sphericon\Generated\Export\Audit\AuditRequestBuilder;
use Sphericon\Generated\Export\Contacts\ContactsRequestBuilder;
use Sphericon\Generated\Export\Erasures\ErasuresRequestBuilder;
use Sphericon\Generated\Export\Events\EventsRequestBuilder;
use Sphericon\Generated\Export\Messages\MessagesRequestBuilder;
use Sphericon\Generated\Export\Removals\RemovalsRequestBuilder;

/**
 * Builds and executes requests for operations under /export
*/
class ExportRequestBuilder extends BaseRequestBuilder 
{
    /**
     * The audit property
    */
    public function audit(): AuditRequestBuilder {
        return new AuditRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The contacts property
    */
    public function contacts(): ContactsRequestBuilder {
        return new ContactsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The erasures property
    */
    public function erasures(): ErasuresRequestBuilder {
        return new ErasuresRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The events property
    */
    public function events(): EventsRequestBuilder {
        return new EventsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The messages property
    */
    public function messages(): MessagesRequestBuilder {
        return new MessagesRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * The removals property
    */
    public function removals(): RemovalsRequestBuilder {
        return new RemovalsRequestBuilder($this->pathParameters, $this->requestAdapter);
    }
    
    /**
     * Instantiates a new ExportRequestBuilder and sets the default values.
     * @param array<string, mixed>|string $pathParametersOrRawUrl Path parameters for the request or a String representing the raw URL.
     * @param RequestAdapter $requestAdapter The request adapter to use to execute the requests.
    */
    public function __construct($pathParametersOrRawUrl, RequestAdapter $requestAdapter) {
        parent::__construct($requestAdapter, [], '{+baseurl}/export');
        if (is_array($pathParametersOrRawUrl)) {
            $this->pathParameters = $pathParametersOrRawUrl;
        } else {
            $this->pathParameters = ['request-raw-url' => $pathParametersOrRawUrl];
        }
    }

}
