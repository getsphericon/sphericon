<?php

namespace Sphericon\Generated\Automations\Item\Report;

use Microsoft\Kiota\Abstractions\Types\Date;

/**
 * Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
*/
class ReportRequestBuilderGetQueryParameters 
{
    /**
     * @var Date|null $from The first Report day of the results, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
    */
    public ?Date $from = null;
    
    /**
     * @var Date|null $to The last Report day of the results, included, at most 366 days from `from`. Not after today, and today without it.
    */
    public ?Date $to = null;
    
    /**
     * @var int|null $version The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version
    */
    public ?int $version = null;
    
    /**
     * Instantiates a new ReportRequestBuilderGetQueryParameters and sets the default values.
     * @param Date|null $from The first Report day of the results, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
     * @param Date|null $to The last Report day of the results, included, at most 366 days from `from`. Not after today, and today without it.
     * @param int|null $version The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version
    */
    public function __construct(?Date $from = null, ?Date $to = null, ?int $version = null) {
        $this->from = $from;
        $this->to = $to;
        $this->version = $version;
    }

}
