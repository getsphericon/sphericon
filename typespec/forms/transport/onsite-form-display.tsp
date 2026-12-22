namespace Sphericon;

/** How a page URL is compared with a rule value. */
enum SiteOnsiteFormURLMatch {
  equals,
  contains,
  startsWith,
  wildcard,
}

model SiteOnsiteFormURLRule {
  operator: SiteOnsiteFormURLMatch;
  value: string;
}

/** The device type determined by the browser's primary pointer. */
enum SiteOnsiteFormDevice {
  desktop,
  mobile,
}

/** Which of the qualifying On-site forms takes precedence. Defaults to normal. */
enum SiteOnsiteFormPriority {
  high,
  normal,
  low,
}

/** When the form can return after a visitor closes it. Defaults to afterDays. */
enum SiteOnsiteFormCloseFrequency {
  neverAgain: "never",
  afterDays,
  nextVisit,
}

/** Whether this is the Visitor's first visit to this site and Workspace. */
enum FormVisitKind {
  newVisitor: "new",
  returning,
}

/** UTM values from the start of the visit. Configured values must all match. */
model FormEntryCampaign {
  source?: string;
  medium?: string;
  campaign?: string;
  term?: string;
  content?: string;
}

/** Public display rules. Conditions from Segments and Visitor attributes stay private.
 * The triggers are combined with OR: the first that fires shows the form, and a form with no
 * trigger shows as soon as its conditions hold. The conditions are combined with AND: a trigger
 * shows the form only while they all hold. An embedded form ignores the triggers. */
model FormDisplayRulesOf<URLRule, EntryCampaign> {
  /** Trigger (OR): seconds after the page load. 0 means not set. */
  @minValue(0)
  @maxValue(86400)
  delaySeconds?: int32;

  /** Page rules, a condition (AND): the page URL must match. */
  urlInclude?: URLRule;

  /** Page rules, a condition (AND): the page URL must not match. */
  urlExclude?: URLRule;

  /** Page rules, a condition (AND): the device type. */
  device?: SiteOnsiteFormDevice;

  /** Condition (AND): a new or a returning Visitor. Checked under Tracker consent granted. */
  visitor?: FormVisitKind;

  /** Condition (AND): the UTM values the visit began with. Checked under Tracker consent granted. */
  entryCampaign?: EntryCampaign;

  /** Condition (AND): the referrer the visit began with. Checked under Tracker consent granted. */
  entryReferrer?: URLRule;

  /** Wait for an explicit site request to show the form, which then ignores the other triggers. */
  manual?: boolean;

  /** Open a popup directly on touch devices. The default shows its teaser first. */
  showPopupDirectly?: boolean;

  /** Trigger (OR): the scroll depth reached, in percent of the page. 0 means not set. */
  @minValue(0)
  @maxValue(100)
  scrollPercent?: int32;

  /** Trigger (OR): exit intent, which fires on a desktop only. */
  exitIntent?: boolean;

  /** Show the form on a click on a matching element, which then ignores the other triggers. */
  clickSelector?: string;

  /** Condition (AND): pages seen in the visit. Checked under Tracker consent granted. */
  @minValue(0)
  minPages?: int32;

  /** Trigger (OR): an Event the tracker records on the page. Never fires without Tracker consent. */
  event?: string;

  /** The data-sphericon-placement name reserved by the site for an embedded form. */
  placement?: string;

  priority?: SiteOnsiteFormPriority;
  closeFrequency?: SiteOnsiteFormCloseFrequency;

  /** Days to wait when closeFrequency is afterDays. Defaults to seven days. */
  @minValue(1)
  closeFrequencyDays?: int32;
}

/** How the On-site form occupies the page, fixed at creation. */
enum SiteOnsiteFormFormat {
  popup,
  slideIn: "slide-in",
  bar,
  embedded,
}

model FormResponseContext {
  @maxLength(2048)
  page?: string;

  @maxLength(2048)
  entryReferrer?: string;

  entryCampaign?: FormEntryCampaign;
}
