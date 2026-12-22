<?php

namespace Sphericon\Generated\Connections;

/**
 * List the Workspace's Connections, ordered by name, a page at a time. Credentials are write-only.
*/
class ConnectionsRequestBuilderGetQueryParameters 
{
    /**
     * @var int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
    */
    public ?int $page = null;
    
    /**
     * @var int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
    */
    public ?int $pageSize = null;
    
    /**
     * Instantiates a new ConnectionsRequestBuilderGetQueryParameters and sets the default values.
     * @param int|null $page The number of the page, from 1: 1 when absent. A page past the last one is empty
     * @param int|null $pageSize Most items on the page: 25 when absent, at most 100; a larger size is refused
    */
    public function __construct(?int $page = null, ?int $pageSize = null) {
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
