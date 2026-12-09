<?php

namespace Sphericon\Generated\CapturedMessages;

/**
 * List the Captured messages, newest first, without their content (read one for it)
*/
class CapturedMessagesRequestBuilderGetQueryParameters 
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
     * Instantiates a new CapturedMessagesRequestBuilderGetQueryParameters and sets the default values.
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
    */
    public function __construct(?int $page = null, ?int $pageSize = null) {
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
