<?php

namespace Sphericon\Generated\AuditEntries;

use DateTime;
use Sphericon\Generated\Models\AuditAction;
use Sphericon\Generated\Models\AuditActorKind;

/**
 * List the Workspace's Audit log, newest first (Enterprise; needs the `audit:read` scope)
*/
class AuditEntriesRequestBuilderGetQueryParameters 
{
    /**
     * @var AuditAction|null $action Only entries with exactly this action
    */
    public ?AuditAction $action = null;
    
    /**
     * @var string|null $actorId Only entries by the actor with this id (a User id or an API token id); ignored for the staff member kind
    */
    public ?string $actorId = null;
    
    /**
     * @var AuditActorKind|null $actorKind Only entries by this kind of actor
    */
    public ?AuditActorKind $actorKind = null;
    
    /**
     * @var DateTime|null $from Only entries at or after this time
    */
    public ?DateTime $from = null;
    
    /**
     * @var string|null $ip Only entries from this client address
    */
    public ?string $ip = null;
    
    /**
     * @var int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
    */
    public ?int $page = null;
    
    /**
     * @var int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
    */
    public ?int $pageSize = null;
    
    /**
     * @var string|null $requestId Only entries made under this request id
    */
    public ?string $requestId = null;
    
    /**
     * @var string|null $targetId Only entries about the target with this id
    */
    public ?string $targetId = null;
    
    /**
     * @var string|null $targetType Only entries about this target type, e.g. integration
    */
    public ?string $targetType = null;
    
    /**
     * @var DateTime|null $to Only entries strictly before this time
    */
    public ?DateTime $to = null;
    
    /**
     * Instantiates a new AuditEntriesRequestBuilderGetQueryParameters and sets the default values.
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
    */
    public function __construct(?AuditAction $action = null, ?string $actorId = null, ?AuditActorKind $actorKind = null, ?DateTime $from = null, ?string $ip = null, ?int $page = null, ?int $pageSize = null, ?string $requestId = null, ?string $targetId = null, ?string $targetType = null, ?DateTime $to = null) {
        $this->action = $action;
        $this->actorId = $actorId;
        $this->actorKind = $actorKind;
        $this->from = $from;
        $this->ip = $ip;
        $this->page = $page;
        $this->pageSize = $pageSize;
        $this->requestId = $requestId;
        $this->targetId = $targetId;
        $this->targetType = $targetType;
        $this->to = $to;
    }

}
