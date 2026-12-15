<?php

namespace Sphericon\Generated\Automations\Item\Report;

use Sphericon\Generated\Models\AutomationReportPeriod;

/**
 * Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it, and each Split of a version (the live one by default) withits paths compared with the first on the goal rate (ADR 0192). Needs the automations:read scope.
*/
class ReportRequestBuilderGetQueryParameters 
{
    /**
     * @var AutomationReportPeriod|null $period The period the results are read over (defaults to 30d)
    */
    public ?AutomationReportPeriod $period = null;
    
    /**
     * @var int|null $version The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version
    */
    public ?int $version = null;
    
    /**
     * Instantiates a new ReportRequestBuilderGetQueryParameters and sets the default values.
     * @param AutomationReportPeriod|null $period The period the results are read over (defaults to 30d)
     * @param int|null $version The version whose Splits are read, by number (defaults to the live one); 404 when the automation has no such published version
    */
    public function __construct(?AutomationReportPeriod $period = null, ?int $version = null) {
        $this->period = $period;
        $this->version = $version;
    }

}
