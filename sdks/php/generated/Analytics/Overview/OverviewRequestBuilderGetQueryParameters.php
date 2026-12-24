<?php

namespace Sphericon\Generated\Analytics\Overview;

use Microsoft\Kiota\Abstractions\Types\Date;
use Sphericon\Generated\Models\AnalyticsInterval;

/**
 * Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
*/
class OverviewRequestBuilderGetQueryParameters 
{
    /**
     * @var Date|null $from The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
    */
    public ?Date $from = null;
    
    /**
     * @var AnalyticsInterval|null $interval Adds `series`, the same figures by day (a period of at most 92 days), week or month. The first and the last may be cut by the period.
    */
    public ?AnalyticsInterval $interval = null;
    
    /**
     * @var Date|null $to The last Report day, included, at most 366 days from `from`. Not after today, and today without it.
    */
    public ?Date $to = null;
    
    /**
     * Instantiates a new OverviewRequestBuilderGetQueryParameters and sets the default values.
     * @param Date|null $from The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
     * @param AnalyticsInterval|null $interval Adds `series`, the same figures by day (a period of at most 92 days), week or month. The first and the last may be cut by the period.
     * @param Date|null $to The last Report day, included, at most 366 days from `from`. Not after today, and today without it.
    */
    public function __construct(?Date $from = null, ?AnalyticsInterval $interval = null, ?Date $to = null) {
        $this->from = $from;
        $this->interval = $interval;
        $this->to = $to;
    }

}
