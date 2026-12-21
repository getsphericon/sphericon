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

/** Public display rules. Conditions from Segments and Visitor attributes stay private. */
model FormDisplayRulesOf<URLRule, EntryCampaign> {
  @minValue(0)
  @maxValue(86400)
  delaySeconds?: int32;

  urlInclude?: URLRule;
  urlExclude?: URLRule;
  device?: SiteOnsiteFormDevice;
  visitor?: FormVisitKind;
  entryCampaign?: EntryCampaign;
  entryReferrer?: URLRule;

  /** Wait for an explicit site request to show the form. */
  manual?: boolean;

  /** Open a popup directly on touch devices. The default shows its teaser first. */
  showPopupDirectly?: boolean;

  @minValue(0)
  @maxValue(100)
  scrollPercent?: int32;

  exitIntent?: boolean;
  clickSelector?: string;

  @minValue(0)
  minPages?: int32;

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
