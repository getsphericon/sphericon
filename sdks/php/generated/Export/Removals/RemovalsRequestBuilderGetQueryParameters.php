<?php

namespace Sphericon\Generated\Export\Removals;

/**
 * Read the Workspace's Removals, oldest first (Enterprise; needs the `export:read` scope).Each line of the body is an `ExportRemovalRow`; every key is always present. A row is neverdeleted for its age, so a consumer resumes from its cursor however long it was away.
*/
class RemovalsRequestBuilderGetQueryParameters 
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
     * Instantiates a new RemovalsRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $cursor Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
     * @param int|null $limit Page size
    */
    public function __construct(?string $cursor = null, ?int $limit = null) {
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
