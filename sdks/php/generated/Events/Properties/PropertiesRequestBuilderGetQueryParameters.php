<?php

namespace Sphericon\Generated\Events\Properties;

/**
 * List the properties the last Events of an action carried, with their types and common values.Read it before writing a Condition or an Event filter over a property: a test of the wrongtype, or of a value written differently, never holds. A filter of a System event takes only thekeys the contract names for its action, and is refused over any other.
*/
class PropertiesRequestBuilderGetQueryParameters 
{
    /**
     * @var string|null $action The Event action whose last Events are read
    */
    public ?string $action = null;
    
    /**
     * Instantiates a new PropertiesRequestBuilderGetQueryParameters and sets the default values.
     * @param string|null $action The Event action whose last Events are read
    */
    public function __construct(?string $action = null) {
        $this->action = $action;
    }

}
