<?php

namespace Sphericon\Generated\Export\Messages;

/**
 * Read the Workspace's Outbound messages, oldest change first (Enterprise; needs the`export:read` scope). Each line of the body is an `ExportMessageRow`; every key isalways present.
*/
class MessagesRequestBuilderGetQueryParameters 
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
     * Instantiates a new MessagesRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $cursor Cursor from the `X-Next-Cursor` header of a previous page; empty reads from the beginning
     * @param int|null $limit Page size
    */
    public function __construct(?string $cursor = null, ?int $limit = null) {
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
