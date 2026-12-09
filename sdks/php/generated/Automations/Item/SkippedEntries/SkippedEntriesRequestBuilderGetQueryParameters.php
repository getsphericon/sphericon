<?php

namespace Sphericon\Generated\Automations\Item\SkippedEntries;

/**
 * List an automation's skipped entries, newest first: the entries its entry checks refused, eachwith its reason. Needs the automations:read scope.
*/
class SkippedEntriesRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $contactId Only the skipped entries of this contact
    */
    public ?string $contactId = null;
    
    /**
     * @var int|null $page Page number (1-based)
    */
    public ?int $page = null;
    
    /**
     * @var int|null $pageSize Page size
    */
    public ?int $pageSize = null;
    
    /**
     * Instantiates a new SkippedEntriesRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $contactId Only the skipped entries of this contact
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
    */
    public function __construct(?string $contactId = null, ?int $page = null, ?int $pageSize = null) {
        $this->contactId = $contactId;
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
