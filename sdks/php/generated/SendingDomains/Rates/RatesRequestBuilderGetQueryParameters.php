<?php

namespace Sphericon\Generated\SendingDomains\Rates;

/**
 * Complaint and bounce rates per sending domain over a trailing window
*/
class RatesRequestBuilderGetQueryParameters 
{
    /**
     * @var int|null $windowDays Trailing window in days (1 to 90)
    */
    public ?int $windowDays = null;
    
    /**
     * Instantiates a new RatesRequestBuilderGetQueryParameters and sets the default values.
     * @param int|null $windowDays Trailing window in days (1 to 90)
    */
    public function __construct(?int $windowDays = null) {
        $this->windowDays = $windowDays;
    }

}
