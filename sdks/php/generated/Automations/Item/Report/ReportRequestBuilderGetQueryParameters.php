<?php

namespace Sphericon\Generated\Automations\Item\Report;

use Sphericon\Generated\Models\AutomationReportPeriod;

/**
 * Read the report: the engagement of the automation's emails over its whole history, the ordersand revenue credited to it and its Revenue per recipient, and its results over a period of Report days in the Workspace time zone (entered, completed,goal_reached, exited and failed enrollments, their average duration and the revenue credited),each with the period just before it. Needs the automations:read scope.
*/
class ReportRequestBuilderGetQueryParameters 
{
    /**
     * @var AutomationReportPeriod|null $period The period the results are read over (defaults to 30d)
    */
    public ?AutomationReportPeriod $period = null;
    
    /**
     * Instantiates a new ReportRequestBuilderGetQueryParameters and sets the default values.
     * @param AutomationReportPeriod|null $period The period the results are read over (defaults to 30d)
    */
    public function __construct(?AutomationReportPeriod $period = null) {
        $this->period = $period;
    }

}
