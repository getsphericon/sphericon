<?php

namespace Sphericon\Generated\Segments;

/**
 * List resources with pagination
*/
class SegmentsRequestBuilderGetQueryParameters 
{
    /**
     * @var bool|null $archived true lists the archived resources instead of the kept ones; the default hides them
    */
    public ?bool $archived = null;
    
    /**
     * @var int|null $page Page number (1-based)
    */
    public ?int $page = null;
    
    /**
     * @var int|null $pageSize Page size
    */
    public ?int $pageSize = null;
    
    /**
     * Instantiates a new SegmentsRequestBuilderGetQueryParameters and sets the default values.
     * @param bool|null $archived true lists the archived resources instead of the kept ones; the default hides them
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
    */
    public function __construct(?bool $archived = null, ?int $page = null, ?int $pageSize = null) {
        $this->archived = $archived;
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
