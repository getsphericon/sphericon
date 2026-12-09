<?php

namespace Sphericon\Generated\Automations\Item\Enrollments;

use Sphericon\Generated\Models\EnrollmentStatus;

/**
 * List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
*/
class EnrollmentsRequestBuilderGetQueryParameters 
{
    /**
     * @var int|null $page Page number (1-based)
    */
    public ?int $page = null;
    
    /**
     * @var int|null $pageSize Page size
    */
    public ?int $pageSize = null;
    
    /**
     * @var EnrollmentStatus|null $status Only Enrollments in this status
    */
    public ?EnrollmentStatus $status = null;
    
    /**
     * Instantiates a new EnrollmentsRequestBuilderGetQueryParameters and sets the default values.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
     * @param EnrollmentStatus|null $status Only Enrollments in this status
    */
    public function __construct(?int $page = null, ?int $pageSize = null, ?EnrollmentStatus $status = null) {
        $this->page = $page;
        $this->pageSize = $pageSize;
        $this->status = $status;
    }

}
