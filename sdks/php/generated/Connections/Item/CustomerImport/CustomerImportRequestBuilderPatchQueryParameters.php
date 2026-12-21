<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport;

/**
 * Save the import mode and the fields selected for manual import. The answer reads back what was saved.
*/
class CustomerImportRequestBuilderPatchQueryParameters 
{
    /**
     * @var string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public ?string $streamId = null;
    
    /**
     * Instantiates a new CustomerImportRequestBuilderPatchQueryParameters and sets the default values.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public function __construct(?string $streamId = null) {
        $this->streamId = $streamId;
    }

}
