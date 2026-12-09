<?php

namespace Sphericon\Generated\Rules;

/**
 * List resources with pagination
*/
class RulesRequestBuilderGetQueryParameters 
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
     * Instantiates a new RulesRequestBuilderGetQueryParameters and sets the default values.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
    */
    public function __construct(?int $page = null, ?int $pageSize = null) {
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
