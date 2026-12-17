<?php

namespace Sphericon\Generated\Connections\Item\OrderEvents;

/**
 * Read a page of verified order deliveries for this Connection, newest first.
*/
class OrderEventsRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $before The cursor from the previous page, omitted for the first page.
    */
    public ?string $before = null;
    
    /**
     * Instantiates a new OrderEventsRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $before The cursor from the previous page, omitted for the first page.
    */
    public function __construct(?string $before = null) {
        $this->before = $before;
    }

}
