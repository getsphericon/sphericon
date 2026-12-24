<?php

namespace Sphericon\Generated\Events;

use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class EventsRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var EventsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?EventsRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new EventsRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param EventsRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?EventsRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new EventsRequestBuilderGetQueryParameters.
     * @param string|null $action Only the Events of this action
     * @param string|null $automationId Only the Events about this Automation: its Enrollments and its messages
     * @param string|null $broadcastId Only the Events about a message of this Broadcast
     * @param string|null $contactId Only the Events linked to this Contact
     * @param bool|null $includeMachine true lists the opens and clicks made by software too; the default leaves them out
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @return EventsRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?string $action = null, ?string $automationId = null, ?string $broadcastId = null, ?string $contactId = null, ?bool $includeMachine = null, ?int $page = null, ?int $pageSize = null): EventsRequestBuilderGetQueryParameters {
        return new EventsRequestBuilderGetQueryParameters($action, $automationId, $broadcastId, $contactId, $includeMachine, $page, $pageSize);
    }

}
