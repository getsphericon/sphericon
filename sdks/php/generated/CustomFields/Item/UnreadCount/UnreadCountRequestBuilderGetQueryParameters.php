<?php

namespace Sphericon\Generated\CustomFields\Item\UnreadCount;

use Sphericon\Generated\Models\CustomFieldType;

/**
 * Count the Contacts whose stored value for the field a candidate type does not read: what a retype to it leaves out of the field's tests. Reads only.
*/
class UnreadCountRequestBuilderGetQueryParameters 
{
    /**
     * @var CustomFieldType|null $type The candidate type
    */
    public ?CustomFieldType $type = null;
    
    /**
     * Instantiates a new UnreadCountRequestBuilderGetQueryParameters and sets the default values.
     * @param CustomFieldType|null $type The candidate type
    */
    public function __construct(?CustomFieldType $type = null) {
        $this->type = $type;
    }

}
