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
     * @var string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
    */
    public ?string $cursor = null;
    
    /**
     * @var int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public ?int $limit = null;
    
    /**
     * Instantiates a new SkippedEntriesRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $contactId Only the skipped entries of this contact
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public function __construct(?string $contactId = null, ?string $cursor = null, ?int $limit = null) {
        $this->contactId = $contactId;
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
