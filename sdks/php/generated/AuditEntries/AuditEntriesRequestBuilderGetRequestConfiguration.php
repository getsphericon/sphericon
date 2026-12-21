<?php

namespace Sphericon\Generated\AuditEntries;

use DateTime;
use Microsoft\Kiota\Abstractions\BaseRequestConfiguration;
use Microsoft\Kiota\Abstractions\RequestOption;
use Sphericon\Generated\Models\AuditAction;
use Sphericon\Generated\Models\AuditActorKind;

/**
 * Configuration for the request such as headers, query parameters, and middleware options.
*/
class AuditEntriesRequestBuilderGetRequestConfiguration extends BaseRequestConfiguration 
{
    /**
     * @var AuditEntriesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public ?AuditEntriesRequestBuilderGetQueryParameters $queryParameters = null;
    
    /**
     * Instantiates a new AuditEntriesRequestBuilderGetRequestConfiguration and sets the default values.
     * @param array<string, array<string>|string>|null $headers Request headers
     * @param array<RequestOption>|null $options Request options
     * @param AuditEntriesRequestBuilderGetQueryParameters|null $queryParameters Request query parameters
    */
    public function __construct(?array $headers = null, ?array $options = null, ?AuditEntriesRequestBuilderGetQueryParameters $queryParameters = null) {
        parent::__construct($headers ?? [], $options ?? []);
        $this->queryParameters = $queryParameters;
    }

    /**
     * Instantiates a new AuditEntriesRequestBuilderGetQueryParameters.
     * @param AuditAction|null $action Only entries with exactly this action
     * @param string|null $actorId Only entries by the actor with this id (a User id or an API token id); ignored for the staff member kind
     * @param AuditActorKind|null $actorKind Only entries by this kind of actor
     * @param DateTime|null $from Only entries at or after this time
     * @param string|null $ip Only entries from this client address
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
     * @param string|null $requestId Only entries made under this request id
     * @param string|null $targetId Only entries about the target with this id
     * @param string|null $targetType Only entries about this target type, e.g. integration
     * @param DateTime|null $to Only entries strictly before this time
     * @return AuditEntriesRequestBuilderGetQueryParameters
    */
    public static function createQueryParameters(?AuditAction $action = null, ?string $actorId = null, ?AuditActorKind $actorKind = null, ?DateTime $from = null, ?string $ip = null, ?int $page = null, ?int $pageSize = null, ?string $requestId = null, ?string $targetId = null, ?string $targetType = null, ?DateTime $to = null): AuditEntriesRequestBuilderGetQueryParameters {
        return new AuditEntriesRequestBuilderGetQueryParameters($action, $actorId, $actorKind, $from, $ip, $page, $pageSize, $requestId, $targetId, $targetType, $to);
    }

}
