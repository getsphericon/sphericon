<?php

namespace Sphericon\Generated\Connections\Item\OrderImport\Run;

/**
 * Import the next page of historical orders, resuming at the saved checkpoint.
*/
class RunRequestBuilderPostQueryParameters 
{
    /**
     * @var string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public ?string $streamId = null;
    
    /**
     * Instantiates a new RunRequestBuilderPostQueryParameters and sets the default values.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public function __construct(?string $streamId = null) {
        $this->streamId = $streamId;
    }

}
