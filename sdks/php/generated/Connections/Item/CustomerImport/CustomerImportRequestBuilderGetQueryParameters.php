<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport;

/**
 * Read the saved import mode and the fields selected for manual import.
*/
class CustomerImportRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public ?string $streamId = null;
    
    /**
     * Instantiates a new CustomerImportRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public function __construct(?string $streamId = null) {
        $this->streamId = $streamId;
    }

}
