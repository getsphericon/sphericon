<?php

namespace Sphericon\Generated\Broadcasts;

use Sphericon\Generated\Models\BroadcastChannel;

/**
 * List the broadcasts of every Channel, each as its summary. A broadcast is created, read and updated at `/<channel>-broadcasts` (ADR 0330).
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
     * @var string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
    */
    public ?string $cursor = null;
    
    /**
     * @var int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public ?int $limit = null;
    
    /**
     * Instantiates a new BroadcastsRequestBuilderGetQueryParameters and sets the default values.
     * @param bool|null $archived true lists the archived broadcasts instead of the kept ones; the default hides them
     * @param BroadcastChannel|null $channel Only the broadcasts on this Channel; every Channel when absent
     * @param string|null $cursor The `nextCursor` of the page before, opaque; absent for the first page
     * @param int|null $limit Most items on the page: 25 when absent, at most 100; a larger limit is refused
    */
    public function __construct(?bool $archived = null, ?BroadcastChannel $channel = null, ?string $cursor = null, ?int $limit = null) {
        $this->archived = $archived;
        $this->channel = $channel;
        $this->cursor = $cursor;
        $this->limit = $limit;
    }

}
