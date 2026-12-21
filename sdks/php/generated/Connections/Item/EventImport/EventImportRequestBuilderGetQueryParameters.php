<?php

namespace Sphericon\Generated\Connections\Item\EventImport;

/**
 * Read the saved configuration and progress of a historical Event stream.
*/
class EventImportRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public ?string $streamId = null;
    
    /**
     * Instantiates a new EventImportRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public function __construct(?string $streamId = null) {
        $this->streamId = $streamId;
    }

}
