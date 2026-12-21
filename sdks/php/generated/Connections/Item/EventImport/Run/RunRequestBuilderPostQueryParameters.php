<?php

namespace Sphericon\Generated\Connections\Item\EventImport\Run;

/**
 * Import one page of historical Events using the saved configuration.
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
