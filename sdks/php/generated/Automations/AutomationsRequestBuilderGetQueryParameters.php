<?php

namespace Sphericon\Generated\Automations;

/**
 * List resources with pagination
*/
class AutomationsRequestBuilderGetQueryParameters 
{
    /**
     * @var bool|null $archived true lists the archived automations instead of the kept ones; the default hides them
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
     * Instantiates a new AutomationsRequestBuilderGetQueryParameters and sets the default values.
     * @param bool|null $archived true lists the archived automations instead of the kept ones; the default hides them
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
    */
    public function __construct(?bool $archived = null, ?int $page = null, ?int $pageSize = null) {
        $this->archived = $archived;
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
