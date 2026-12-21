<?php

namespace Sphericon\Generated\Connections\Item\OrderImport;

/**
 * Read the saved progress of this store's historical order import.
*/
class OrderImportRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public ?string $streamId = null;
    
    /**
     * Instantiates a new OrderImportRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public function __construct(?string $streamId = null) {
        $this->streamId = $streamId;
    }

}
