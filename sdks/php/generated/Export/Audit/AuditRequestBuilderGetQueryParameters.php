<?php

namespace Sphericon\Generated\Export\Audit;

/**
 * Read the Workspace's Audit entries, oldest first (Enterprise; needs the `export:read`scope and the `audit` feature). Each line of the body is an `ExportAuditRow`; every keyis always present. The Audit log list is the human read; this is the machine stream.
*/
class AuditRequestBuilderGetQueryParameters 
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
     * Instantiates a new AuditRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $cursor Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
     * @param int|null $limit Page size
    */
    public function __construct(?string $cursor = null, ?int $limit = null) {
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
