<?php

namespace Sphericon\Generated\Export\Events;

/**
 * Read the Workspace's Events, oldest change first (Enterprise; needs the `export:read`scope). Each line of the body is an `ExportEventRow`; every key is always present.
*/
class EventsRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $cursor Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
    */
    public ?string $cursor = null;
    
    /**
     * @var int|null $limit Page size
    */
    public ?int $limit = null;
    
    /**
     * Instantiates a new EventsRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $cursor Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
     * @param int|null $limit Page size
    */
    public function __construct(?string $cursor = null, ?int $limit = null) {
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
