<?php

namespace Sphericon\Generated\Auth\Tokens;

/**
 * List the Workspace's API tokens, newest first, a page at a time
*/
class TokensRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
    */
    public ?string $cursor = null;
    
    /**
     * @var int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public ?int $limit = null;
    
    /**
     * Instantiates a new TokensRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public function __construct(?string $cursor = null, ?int $limit = null) {
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
