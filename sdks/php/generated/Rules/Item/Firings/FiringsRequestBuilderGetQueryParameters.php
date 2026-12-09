<?php

namespace Sphericon\Generated\Rules\Item\Firings;

/**
 * List a Rule's Firings, newest first. Needs the automations:read scope.
*/
class FiringsRequestBuilderGetQueryParameters 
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
     * Instantiates a new FiringsRequestBuilderGetQueryParameters and sets the default values.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
    */
    public function __construct(?int $page = null, ?int $pageSize = null) {
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
