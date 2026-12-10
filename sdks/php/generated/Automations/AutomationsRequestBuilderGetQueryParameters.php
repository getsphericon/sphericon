<?php

namespace Sphericon\Generated\Automations;

/**
 * List resources, newest first, a page at a time (ADR 0222)
*/
class AutomationsRequestBuilderGetQueryParameters 
{
    /**
     * @var bool|null $archived true lists the archived automations instead of the kept ones; the default hides them
    */
    public ?bool $archived = null;
    
    /**
     * @var string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
    */
    public ?string $cursor = null;
    
    /**
     * @var int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public ?int $limit = null;
    
    /**
     * Instantiates a new AutomationsRequestBuilderGetQueryParameters and sets the default values.
     * @param bool|null $archived true lists the archived automations instead of the kept ones; the default hides them
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public function __construct(?bool $archived = null, ?string $cursor = null, ?int $limit = null) {
        $this->archived = $archived;
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
