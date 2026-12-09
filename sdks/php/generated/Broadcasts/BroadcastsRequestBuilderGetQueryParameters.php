<?php

namespace Sphericon\Generated\Broadcasts;

use Sphericon\Generated\Models\BroadcastChannel;

/**
 * List the broadcasts of every Channel, each as its summary
*/
class BroadcastsRequestBuilderGetQueryParameters 
{
    /**
     * @var bool|null $archived true lists the archived broadcasts instead of the kept ones; the default hides them
    */
    public ?bool $archived = null;
    
    /**
     * @var BroadcastChannel|null $channel Only the broadcasts on this Channel; every Channel when absent
    */
    public ?BroadcastChannel $channel = null;
    
    /**
     * @var int|null $page Page number (1-based)
    */
    public ?int $page = null;
    
    /**
     * @var int|null $pageSize Page size
    */
    public ?int $pageSize = null;
    
    /**
     * Instantiates a new BroadcastsRequestBuilderGetQueryParameters and sets the default values.
     * @param bool|null $archived true lists the archived broadcasts instead of the kept ones; the default hides them
     * @param BroadcastChannel|null $channel Only the broadcasts on this Channel; every Channel when absent
     * @param int|null $page Page number (1-based)
     * @param int|null $pageSize Page size
    */
    public function __construct(?bool $archived = null, ?BroadcastChannel $channel = null, ?int $page = null, ?int $pageSize = null) {
        $this->archived = $archived;
        $this->channel = $channel;
        $this->page = $page;
        $this->pageSize = $pageSize;
    }

}
