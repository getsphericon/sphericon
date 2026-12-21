<?php

namespace Sphericon\Generated\Connections\Item\CustomerImport\Previews;

/**
 * Preview the fields in a page from the connected store.
*/
class PreviewsRequestBuilderPostQueryParameters 
{
    /**
     * @var string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public ?string $streamId = null;
    
    /**
     * Instantiates a new PreviewsRequestBuilderPostQueryParameters and sets the default values.
     * @param string|null $streamId Stable Import stream identifier declared by the Data source.
    */
    public function __construct(?string $streamId = null) {
        $this->streamId = $streamId;
    }

}
