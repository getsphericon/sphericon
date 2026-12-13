<?php

namespace Sphericon\Generated\Automations\Item\Enrollments;

use Sphericon\Generated\Models\EnrollmentProgressState;

/**
 * List an Automation's Enrollments, newest first. Needs the enrollments:read scope.
*/
class EnrollmentsRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
    */
    public ?string $cursor = null;
    
    /**
     * @var int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public ?int $limit = null;
    
    /**
     * @var EnrollmentProgressState|null $progressState Only Enrollments in this progress state
    */
    public ?EnrollmentProgressState $progressState = null;
    
    /**
     * Instantiates a new EnrollmentsRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
     * @param EnrollmentProgressState|null $progressState Only Enrollments in this progress state
    */
    public function __construct(?string $cursor = null, ?int $limit = null, ?EnrollmentProgressState $progressState = null) {
        $this->cursor = $cursor;
        $this->limit = $limit;
        $this->progressState = $progressState;
    }

}
