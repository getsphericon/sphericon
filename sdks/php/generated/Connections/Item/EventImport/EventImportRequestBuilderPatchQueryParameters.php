<?php

namespace Sphericon\Generated\Connections\Item\EventImport;

/**
 * Save the configuration of a historical Event stream.
*/
class EventImportRequestBuilderPatchQueryParameters 
{
    /**
     * @var string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public ?string $streamId = null;
    
    /**
     * Instantiates a new EventImportRequestBuilderPatchQueryParameters and sets the default values.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public function __construct(?string $streamId = null) {
        $this->streamId = $streamId;
    }

}
