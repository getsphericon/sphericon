// A Condition's tree, typed by the place it is used (ADR 0181): /ui and /api show and take it the
// same way. One group template, ConditionOf, takes the union of the entries a place admits; each
// place declares that union once per form, the request's closed and the response's open (ADR
// 0148). TypeSpec cannot spread one union into another, so a place's union lists the shared leaves
// itself. A leaf or test whose fields hold no union has a twin (`model TagLeafInput is TagLeaf`);
// one that holds a union is a template instantiated once per form.

namespace Sphericon;

/** How a condition group combines its entries */
enum ConditionCombinator {
  and,
  or,
}

/** How a text test compares the value with its own */
enum TextOperator {
  eq,
  neq,
  contains,
  beginsWith,
}

/** A test of a text value. On a Contact attribute or an Event's property, contains is a
 * case-insensitive substring. On a Custom field, contains holds when the field's value is a list
 * that holds `value`, and a number or boolean field's eq and neq compare the text of its value. */
model TextTest {
  kind: "text";

  /** How the value compares */
  operator: TextOperator;

  /** The text compared with */
  value: string;
}

/** How a number test compares the value with its own: greater than, greater than or equal, less
 * than, or less than or equal */
enum NumberOperator {
  gt,
  gte,
  lt,
  lte,
}

/** A test of a number. A missing value, or one that is not a number (text, a boolean, null, a
 * list), fails it. */
model NumberTest {
  kind: "number";

  /** How the value compares */
  operator: NumberOperator;

  /** The number compared with */
  value: float64;
}

/** Which side of `day` a moment is on. The day is whole on both sides, so a moment on it is on
 * neither: before is earlier than the start of the day, after is from the start of the next day */
enum MomentOperator {
  before,
  after,
}

/** A test of a moment: before or after a calendar day. The day begins and ends in the workspace's
 * time zone, where a date without a time, or a date-time without a UTC offset, is read too; a
 * birthday is a date, compared with the day as one. A missing value, or one that is neither a date
 * nor a date-time, fails it. */
model MomentTest {
  kind: "moment";

  /** Which side of `day` the moment is on */
  operator: MomentOperator;

  /** The calendar day compared with */
  day: plainDate;
}

/** A test of a moment: within the last `days` days up to now, so a moment still to come is not
 * within. A moment is read as for the moment test. */
model WithinLastTest {
  kind: "withinLast";

  /** The window, in days back from now */
  @minValue(1)
  days: int32;
}

/** Whether a value is set */
enum PresenceOperator {
  set,
  notSet,
}

/** A test of whether a value is set at all */
model PresenceTest {
  kind: "presence";

  /** Set or not set */
  operator: PresenceOperator;
}

model TextTestInput is TextTest;
model NumberTestInput is NumberTest;
model MomentTestInput is MomentTest;
model WithinLastTestInput is WithinLastTest;
model PresenceTestInput is PresenceTest;

/** What a test of a Contact attribute or of a detail of its source asks, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AttributeTest {
  text: TextTest,
  presence: PresenceTest,
}

/** What a test of a Contact attribute or of a detail of its source asks, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AttributeTestInput {
  text: TextTestInput,
  presence: PresenceTestInput,
}

/** What a test of the Contact's birthday asks of it, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BirthdayTest {
  moment: MomentTest,
  withinLast: WithinLastTest,
}

/** What a test of the Contact's birthday asks of it, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BirthdayTestInput {
  moment: MomentTestInput,
  withinLast: WithinLastTestInput,
}

/** What a Custom field test asks of the field's value, by `kind`. Which tests and operators a
 * field takes depends on its type, which the Custom field lists as `conditionTests`; a test the
 * type does not take is refused when the Condition is saved. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union CustomFieldTest {
  text: TextTest,
  number: NumberTest,
  moment: MomentTest,
  withinLast: WithinLastTest,
  presence: PresenceTest,
}

/** What a Custom field test asks of the field's value, by `kind`. Which tests and operators a
 * field takes depends on its type, which the Custom field lists as `conditionTests`; a test the
 * type does not take is refused when the Condition is saved. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union CustomFieldTestInput {
  text: TextTestInput,
  number: NumberTestInput,
  moment: MomentTestInput,
  withinLast: WithinLastTestInput,
  presence: PresenceTestInput,
}

/** What a property test asks of the property's value, by `kind`. A key the Event lacks fails
 * every test; a text test fails on a value that is not text; set holds for a text value and notSet
 * for an explicit null. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union PropertyTest {
  text: TextTest,
  number: NumberTest,
  presence: PresenceTest,
}

/** What a property test asks of the property's value, by `kind`. A key the Event lacks fails
 * every test; a text test fails on a value that is not text; set holds for a text value and notSet
 * for an explicit null. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union PropertyTestInput {
  text: TextTestInput,
  number: NumberTestInput,
  presence: PresenceTestInput,
}

/** A test that holds when at least one element of a list passes the whole filter.
 * Separate list tests may match different elements. A missing key, a value that is not
 * a list, or an empty list fails the test. */
model ListTestOf<Filter> {
  kind: "list";
  filter: Filter;
}

model ListTest is ListTestOf<ElementFilter>;
model ListTestInput is ListTestOf<ElementFilterInput>;

/** Compare a boolean Event property with true or false. */
enum BooleanPropertyOperator {
  isTrue,
  isFalse,
}

model BooleanPropertyTest {
  kind: "boolean";
  operator: BooleanPropertyOperator;
}

model BooleanPropertyTestInput is BooleanPropertyTest;

/** What a test asks of an Event property, including a filter of one list element. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventPropertyTest {
  text: TextTest,
  number: NumberTest,
  presence: PresenceTest,
  boolean: BooleanPropertyTest,
  list: ListTest,
}

/** What a test asks of an Event property, including a filter of one list element. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventPropertyTestInput {
  text: TextTestInput,
  number: NumberTestInput,
  presence: PresenceTestInput,
  boolean: BooleanPropertyTestInput,
  list: ListTestInput,
}

/** How a test of a Contact's Engagement tracking consent compares it with a state: it reads as
 * the state, or it does not */
enum StateOperator {
  eq,
  neq,
}

/** A test of a Contact's Engagement tracking consent against a state. eq holds where the consent
 * reads as `value`; neq holds everywhere else, where none is recorded included, so a test and its
 * negation split every Contact. */
model EngagementTrackingStateTest {
  kind: "text";

  /** Whether the consent reads as the state, or does not */
  operator: StateOperator;

  /** The state compared with */
  value: EngagementTrackingState;
}

model EngagementTrackingStateTestInput is EngagementTrackingStateTest;

/** What a test of a Contact's Engagement tracking consent on one Channel asks of it, by `kind`: a
 * comparison with `granted` or `denied`, or a presence test of whether any is recorded. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EngagementTrackingTest {
  text: EngagementTrackingStateTest,
  presence: PresenceTest,
}

/** What a test of a Contact's Engagement tracking consent on one Channel asks of it, by `kind`: a
 * comparison with `granted` or `denied`, or a presence test of whether any is recorded. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EngagementTrackingTestInput {
  text: EngagementTrackingStateTestInput,
  presence: PresenceTestInput,
}

/** A test of the kind of a Contact's source. eq holds where the source is of the kind `value`,
 * neq where it is of another one. An unknown source (the Contact has none) fails both, so only the
 * negation of a group holds for it; a `direct` source is a kind like any other. */
model SourceKindStateTest {
  kind: "text";

  /** Whether the kind is the value, or another */
  operator: StateOperator;

  /** The kind compared with */
  value: ContactSourceKind;
}

model SourceKindStateTestInput is SourceKindStateTest;

/** What a test of the kind of a Contact's source asks of it, by `kind`: a comparison with a kind,
 * or a presence test, where `notSet` holds for an unknown source */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SourceKindTest {
  text: SourceKindStateTest,
  presence: PresenceTest,
}

/** What a test of the kind of a Contact's source asks of it, by `kind`: a comparison with a kind,
 * or a presence test, where `notSet` holds for an unknown source */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SourceKindTestInput {
  text: SourceKindStateTestInput,
  presence: PresenceTestInput,
}

/** Which of a Contact's two sources a test reads */
enum SourcePosition {
  first,
  last,
}

/** What a source says beside its kind */
enum SourceDetail {
  campaignId,
  campaignName,
  utmSource,
  utmMedium,
  utmTerm,
  utmContent,
  referrer,
}

/** A test of the kind of the Contact's first or last source (ADR 0425) */
model SourceLeafOf<Test> {
  kind: "source";

  /** The first source or the last */
  position: SourcePosition;

  /** What it asks of the source's kind */
  test: Test;
}

/** A test of one detail of the Contact's first or last source. A text test compares as on a Contact
 * attribute. A detail the source does not give, and every detail of an unknown source, is a missing
 * value: it fails every text test, `neq` included, and holds for `notSet`. `referrer` is the page
 * before the visit as the source keeps it: scheme, host and path, such as
 * `https://news.example.com/post`. */
model SourceDetailLeafOf<Test> {
  kind: "sourceDetail";

  /** The first source or the last */
  position: SourcePosition;

  /** The detail tested */
  detail: SourceDetail;

  /** What it asks of the detail */
  test: Test;
}

/** A text attribute of a Contact */
enum ContactAttribute {
  email,
  phone,
  subject_id,
  first_name,
  last_name,
  time_zone,
  country,
  locale,
  city,
}

/** A test of a Contact's text attribute */
model AttributeLeafOf<Test> {
  kind: "attribute";

  /** The attribute tested. A Contact holds a `country` as its ISO 3166-1 alpha-2 code (`DE`), a
   * `locale` as a language tag (`en-US`), a `time_zone` as an IANA name (`Europe/Berlin`) and a `phone`
   * as an E.164 number (`+4930123456`). */
  attribute: ContactAttribute;

  /** What it asks of the attribute */
  test: Test;
}

/** A test of the Contact's date of birth */
model BirthdayLeafOf<Test> {
  kind: "birthday";

  /** What it asks of the birthday */
  test: Test;
}

/** Whether a Contact has a Tag */
enum HasOperator {
  has,
  doesNotHave,
}

/** A test of whether a Contact has the Tag called `name` */
model TagLeaf {
  kind: "tag";

  /** The Tag's name */
  name: string;

  /** Has it or does not */
  operator: HasOperator;
}

/** Whether a Contact's Channel state is one of the states named, or none of them */
enum ChannelStateOperator {
  `is`,
  isNot,
}

/** A test of the Contact's Channel state on one Channel (ADR 0213), read live as a Broadcast meets
 * it: is holds where the state is one of `states`, isNot where it is none of them, so a test and its
 * negation split every Contact. A Contact without a Destination on the Channel is `none`; on Telegram
 * a Contact reads as its chat that fares best. A phone that can be texted is `sms is may_receive`, a
 * Telegram chat bound `telegram isNot none`. */
model ChannelStateLeaf {
  kind: "channelState";

  /** The Channel whose state is tested */
  channel: ChannelStateChannel;

  /** Whether the state is one of the states, or none of them */
  operator: ChannelStateOperator;

  /** The states compared with */
  @minItems(1)
  states: ChannelState[];
}

/** A test of the Contact's Engagement tracking consent on one Channel (ADR 0120), read live as
 * recorded, whatever the Workspace's default: on email the consent of its email address, on sms of
 * its phone, on telegram of its own chats, which read `denied` when any is denied, `granted` when it
 * has one and all are granted, and as none recorded otherwise. A Contact without a Destination on
 * the Channel has none recorded. */
model EngagementTrackingLeafOf<Test> {
  kind: "engagementTracking";

  /** The Channel whose consent is tested */
  channel: EngagementTrackingChannel;

  /** What it asks of the consent */
  test: Test;
}

/** A test of a Custom field of the Workspace, its key in a field of its own */
model CustomFieldLeafOf<Test> {
  kind: "customField";

  /** The Custom field's key */
  key: string;

  /** What it asks of the field's value */
  test: Test;
}

/** How an event count is bounded: at least `times`, or at most `times` */
enum EventCountOperator {
  atLeast,
  atMost,
}

/** A System action and the explicit set of Channels to count. An action without a Channel takes an empty set. */
model CountSystemEventSelection {
  kind: "system";
  action: CountSystemEventAction;
  channels: ChannelStateChannel[];
}

/** A System action or a customer action to count. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventCountSelection {
  system: CountSystemEventSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

model CountSystemEventSelectionInput is CountSystemEventSelection;
model CountCustomerEventSelectionInput is CustomerEventSelection;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventCountSelectionInput {
  system: CountSystemEventSelectionInput,
  customer: CountCustomerEventSelectionInput,
  instanceActivity: InstanceActivityEventSelectionInput,
}

/** A count of how many times a Contact performed an Event action, over all time or within the
 * last `withinDays` days, of the Events that pass its `filter` (ADR 0153). Performed is atLeast 1,
 * not performed is atMost 0; "exactly" is a group of both. Engagement Events made by software
 * (machine opens and clicks) are not counted. All time is every Event the Contact ever recorded
 * (ADR 0215). */
model EventLeafOf<Filter, Selection> {
  kind: "event";

  /** The Event action and applicable Channels counted */
  selection: Selection;

  /** How the count is bounded */
  operator: EventCountOperator;

  /** The bound: atLeast takes 1 or more, atMost 0 or more */
  @minValue(0)
  times: int32;

  /** Count only the Events of the last this many days; absent counts all time */
  @minValue(1)
  withinDays?: int32;

  /** Count only the Events whose properties pass these tests, as an Event matcher's filter does;
   * absent, every Event of the action counts. On a message's sent, delivery and engagement Events
   * it may name the Broadcast or Automation that sent the message (`sentBy`). The `tag` of
   * contact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed, tested by eq or neq,
   * name a Tag or Custom field, which is then kept from removal while the Condition names it. */
  filter?: Filter;
}

/** What sends the message a message's System event is about */
enum MessageSender {
  broadcast,
  automation,
}

/** A test of what sent the message a message's sent, delivery or engagement System event is about
 * (ADR 0153, ADR 0180): the Broadcast or the Automation named by its id, archived or not, which the
 * Event carries as its `broadcastId` or `automationId`. A filter of any other action refuses it, and
 * so does one that names a Broadcast or Automation the Workspace does not have. */
model SentByLeaf {
  kind: "sentBy";

  /** Whether a Broadcast or an Automation sent it */
  sender: MessageSender;

  /** The Broadcast's or the Automation's id */
  id: EntityId;
}

/** What a test of an Enrollment's own message asks of it: that it was opened (an email Step's
 * message only) or clicked */
enum MessageEngagement {
  opened,
  clicked,
}

/** A test of the message a send Step of the Automation sent to this Enrollment (ADR 0122): whether
 * it was opened or clicked, by the first human open or click stamped on it, so an open or click by
 * a machine never counts (ADR 0053). It is unknown, never false, when the message went out
 * untracked, when its tracking was withdrawn since (ADR 0120), when the Step was skipped and when
 * the Enrollment never passed it, so a Branch holding it needs its unknown path. The Step must be a
 * send Step that can come before the Branch: an email Step for `opened`, any send Step for
 * `clicked`. A Step a test names cannot be removed. */
model StepMessageLeaf {
  kind: "stepMessage";

  /** The send Step's id */
  step: StepId;

  /** Whether the message was opened or clicked */
  engagement: MessageEngagement;
}

/** The Event that fired a Rule, whose properties a property test reads */
model TriggerSource {
  kind: "trigger";
}

model TriggerSourceInput is TriggerSource;

/** The Event a Wait for event of the Automation arrived on, kept by the Enrollment under the Wait
 * for event's name (ADR 0136), whose properties a property test reads. The Wait for event must be
 * one that can come before the Step holding the test. Where the Enrollment keeps no copy of it
 * (the Wait for event timed out, or its path never passed it), the test fails. */
model AwaitedSource {
  kind: "awaited";

  /** The Wait for event's name */
  name: StepName;
}

model AwaitedSourceInput is AwaitedSource;

/** The JSON object an HTTP step of the Automation answered with, kept by the Enrollment under the
 * HTTP step's name (ADR 0161), whose keys a property test reads. The HTTP step must be one that can
 * come before the Branch holding the test. Where the Enrollment keeps no body of it (the path never
 * passed it, or its body was not a JSON object it could keep), the test fails. */
model HttpSource {
  kind: "http";

  /** The HTTP step's name */
  name: StepName;
}

model HttpSourceInput is HttpSource;

/** Whose properties a Rule's property test reads, by `kind`: the triggering Event */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union RulePropertySource {
  trigger: TriggerSource,
}

/** Whose properties a Rule's property test reads, by `kind`: the triggering Event */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union RulePropertySourceInput {
  trigger: TriggerSourceInput,
}

/** Whose property a Set field Step copies, by `kind`: the Event the Enrollment began with, the one
 * an earlier Wait for event arrived on, or the body an earlier HTTP step answered with */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union StepPropertySource {
  trigger: TriggerSource,
  awaited: AwaitedSource,
  http: HttpSource,
}

/** Whose property a Set field Step copies, by `kind`: the Event the Enrollment began with, the one
 * an earlier Wait for event arrived on, or the body an earlier HTTP step answered with */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union StepPropertySourceInput {
  trigger: TriggerSourceInput,
  awaited: AwaitedSourceInput,
  http: HttpSourceInput,
}

/** Whose properties a Branch path's property test reads, by `kind`: the Event the Enrollment
 * began with, the one an earlier Wait for event arrived on, or the body an earlier HTTP step
 * answered with */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BranchPropertySource {
  trigger: TriggerSource,
  awaited: AwaitedSource,
  http: HttpSource,
}

/** Whose properties a Branch path's property test reads, by `kind`: the Event the Enrollment
 * began with, the one an earlier Wait for event arrived on, or the body an earlier HTTP step
 * answered with */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BranchPropertySourceInput {
  trigger: TriggerSourceInput,
  awaited: AwaitedSourceInput,
  http: HttpSourceInput,
}

/** Whose properties a Wait for event's property test reads, by `kind`: the Event the Enrollment
 * began with, or the one an earlier Wait for event arrived on. The Event the Wait for event awaits
 * is tested by its matcher's filter. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WaitForEventPropertySource {
  trigger: TriggerSource,
  awaited: AwaitedSource,
}

/** Whose properties a Wait for event's property test reads, by `kind`: the Event the Enrollment
 * began with, or the one an earlier Wait for event arrived on. The Event the Wait for event awaits
 * is tested by its matcher's filter. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WaitForEventPropertySourceInput {
  trigger: TriggerSourceInput,
  awaited: AwaitedSourceInput,
}

/** A test of one property of an Event: whose it is in `of`, its key in a field of its own, so a
 * key holding a dot is one key */
model PropertyLeafOf<Of, Test> {
  kind: "property";

  /** Whose property it is */
  of: Of;

  /** The property's key */
  key: string;

  /** What it asks of the property's value */
  test: Test;
}

/** A test of one property of the Event or line a filter is about, its key in a field of its own,
 * so a key holding a dot is one key. It names no subject: a filter tests the one object it is
 * about. */
model FilterPropertyLeafOf<Test> {
  kind: "property";

  /** The property's key */
  key: string;

  /** What it asks of the property's value */
  test: Test;
}

/** A key of a line of an Order, the product keys an Order keeps (ADR 0162): what a line filter tests */
enum LineKey {
  product_id,
  sku,
  name,
  category,
  brand,
  variant,
  quantity,
  price,
}

/** A test of one key of the line a line filter is about. It names no subject, and only a `LineKey`
 * is a key of a line. */
model LineFilterPropertyLeafOf<Test> {
  kind: "property";

  /** The line's key */
  key: LineKey;

  /** What it asks of the key's value */
  test: Test;
}

model AttributeLeaf is AttributeLeafOf<AttributeTest>;
model AttributeLeafInput is AttributeLeafOf<AttributeTestInput>;
model BirthdayLeaf is BirthdayLeafOf<BirthdayTest>;
model BirthdayLeafInput is BirthdayLeafOf<BirthdayTestInput>;
model TagLeafInput is TagLeaf;
model ChannelStateLeafInput is ChannelStateLeaf;
model EngagementTrackingLeaf
  is EngagementTrackingLeafOf<EngagementTrackingTest>;
model EngagementTrackingLeafInput
  is EngagementTrackingLeafOf<EngagementTrackingTestInput>;
model SourceLeaf is SourceLeafOf<SourceKindTest>;
model SourceLeafInput is SourceLeafOf<SourceKindTestInput>;
model SourceDetailLeaf is SourceDetailLeafOf<AttributeTest>;
model SourceDetailLeafInput is SourceDetailLeafOf<AttributeTestInput>;
model CustomFieldLeaf is CustomFieldLeafOf<CustomFieldTest>;
model CustomFieldLeafInput is CustomFieldLeafOf<CustomFieldTestInput>;
model EventLeaf is EventLeafOf<EventFilter, EventCountSelection>;
model EventLeafInput is EventLeafOf<EventFilterInput, EventCountSelectionInput>;

/** A test of how many Orders a Contact has: at least or at most `times`, over all time or within the
 * last `withinDays` days of their placement. "No Order in 90 days" is atMost 0 within 90 days, which
 * a Contact who never ordered also meets. A cancelled Order is not counted; a refunded one is, in
 * any currency (ADR 0162). */
model OrderCountTestOf<Filter> {
  measure: "count";

  /** How the count is bounded */
  operator: EventCountOperator;

  /** The bound: zero or more */
  @minValue(0)
  times: int32;

  /** Count only the Orders placed in the last this many days; absent counts all time */
  @minValue(1)
  withinDays?: int32;

  /** Narrow the Orders to those with a line matching this filter on the line's keys, the `LineKey`s (ADR 0162, ADR 0180). An
   * Order without lines matches none; the measure is taken over the Orders that pass, whole. */
  line?: Filter;
}

model OrderCountTest is OrderCountTestOf<LineFilter>;
model OrderCountTestInput is OrderCountTestOf<LineFilterInput>;

/** A test of the net revenue of a Contact's Orders in one currency: at least or at most `amount`,
 * over all time or within the last `withinDays` days of their placement. It sums the net revenue of
 * the Orders in `currency` only, which an Order's refunds and cancellation already lower, a refund
 * made after the window included; nothing is converted, and the Workspace's reporting currency is
 * not read (ADR 0162). */
model OrderRevenueTestOf<Filter> {
  measure: "revenue";

  /** How the revenue is bounded */
  operator: EventCountOperator;

  /** The bound, a decimal string in the main unit of `currency`, such as `50.00` or `50` for USD: zero or
   * more, and refused with more decimal places than ISO 4217 gives the currency */
  @pattern("^\\d+(\\.\\d+)?$")
  amount: string;

  /** The currency of the Orders summed and of the bound */
  currency: CurrencyCode;

  /** Sum only the Orders placed in the last this many days; absent sums all time */
  @minValue(1)
  withinDays?: int32;

  /** Narrow the Orders to those with a line matching this filter on the line's keys, the `LineKey`s (ADR 0162, ADR 0180). An
   * Order without lines matches none; the revenue is the whole net revenue of the Orders that pass, never the lines' amounts. */
  line?: Filter;
}

model OrderRevenueTest is OrderRevenueTestOf<LineFilter>;
model OrderRevenueTestInput is OrderRevenueTestOf<LineFilterInput>;

/** When the last Order was placed, as a moment test or a window: before or after a day, or
 * within the last days, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union OrderLastWhen {
  moment: MomentTest,
  withinLast: WithinLastTest,
}

/** When the last Order was placed, as a moment test or a window, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union OrderLastWhenInput {
  moment: MomentTestInput,
  withinLast: WithinLastTestInput,
}

/** A test of when a Contact's last Order was placed: a Contact with no Order, or only cancelled
 * ones, matches none of them (ADR 0162) */
model OrderLastTestOf<When, Filter> {
  measure: "last";

  /** Before or after a day, or within the last days, of the placement of the last Order */
  when: When;

  /** Narrow the Orders to those with a line matching this filter on the line's keys, the `LineKey`s (ADR 0162, ADR 0180). An
   * Order without lines matches none; the last Order is the last of those that pass. */
  line?: Filter;
}

model OrderLastTest is OrderLastTestOf<OrderLastWhen, LineFilter>;
model OrderLastTestInput is OrderLastTestOf<
  OrderLastWhenInput,
  LineFilterInput
>;

/** What an `order` test measures, by `measure` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "measure" })
union OrderTest {
  count: OrderCountTest,
  revenue: OrderRevenueTest,
  last: OrderLastTest,
}

/** What an `order` test measures, by `measure` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "measure" })
union OrderTestInput {
  count: OrderCountTestInput,
  revenue: OrderRevenueTestInput,
  last: OrderLastTestInput,
}

/** A test of a Contact's Orders (ADR 0162): how many they placed, the net revenue of those in a currency, or when the last one was placed.
 * The window and the last one read an Order's placement time, the source time of its
 * `Order Completed`. */
model OrderLeafOf<Test> {
  kind: "order";

  /** What it measures and the bound */
  test: Test;
}

model OrderLeaf is OrderLeafOf<OrderTest>;
model OrderLeafInput is OrderLeafOf<OrderTestInput>;
model SentByLeafInput is SentByLeaf;
model StepMessageLeafInput is StepMessageLeaf;
model RulePropertyLeaf is PropertyLeafOf<RulePropertySource, EventPropertyTest>;
/** A test of a Branch property from `of`, using a literal property key. List tests apply to the triggering or awaited Event.
 * HTTP response properties take text, number, or presence tests. */
model BranchPropertyLeaf is PropertyLeafOf<
  BranchPropertySource,
  EventPropertyTest
>;
/** A test of a Branch property from `of`, using a literal property key. List tests apply to the triggering or awaited Event.
 * HTTP response properties take text, number, or presence tests. */
model BranchPropertyLeafInput is PropertyLeafOf<
  BranchPropertySourceInput,
  EventPropertyTestInput
>;
model RulePropertyLeafInput is PropertyLeafOf<
  RulePropertySourceInput,
  EventPropertyTestInput
>;
model WaitForEventPropertyLeaf is PropertyLeafOf<
  WaitForEventPropertySource,
  EventPropertyTest
>;
model WaitForEventPropertyLeafInput is PropertyLeafOf<
  WaitForEventPropertySourceInput,
  EventPropertyTestInput
>;
model FilterPropertyLeaf is FilterPropertyLeafOf<EventPropertyTest>;
model FilterPropertyLeafInput is FilterPropertyLeafOf<EventPropertyTestInput>;
model LineFilterPropertyLeaf is LineFilterPropertyLeafOf<PropertyTest>;
model LineFilterPropertyLeafInput
  is LineFilterPropertyLeafOf<PropertyTestInput>;

/** A group of a Condition: its entries combined with and/or, optionally negated. An empty group
 * matches every Contact (an empty negated group matches none). */
model ConditionOf<Node> {
  kind: "group";

  /** How the entries combine */
  combinator: ConditionCombinator;

  /** Negate the whole group */
  not?: boolean;

  /** The group's tests and nested groups */
  entries: Node[];
}

// A place's union is named …Node so that it sorts after its group (…Condition): the TS generator
// then breaks the recursion at the group's `entries`, and every union stays a discriminated one.

/** An entry of a Segment's Condition, by `kind`: a test of the Contact, an event count or a nested
 * group */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SegmentConditionNode {
  group: SegmentCondition,
  attribute: AttributeLeaf,
  birthday: BirthdayLeaf,
  tag: TagLeaf,
  channelState: ChannelStateLeaf,
  engagementTracking: EngagementTrackingLeaf,
  source: SourceLeaf,
  sourceDetail: SourceDetailLeaf,
  customField: CustomFieldLeaf,
  event: EventLeaf,
  order: OrderLeaf,
}

/** An entry of a Segment's Condition, by `kind`: a test of the Contact, an event count or a nested
 * group */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union SegmentConditionNodeInput {
  group: SegmentConditionInput,
  attribute: AttributeLeafInput,
  birthday: BirthdayLeafInput,
  tag: TagLeafInput,
  channelState: ChannelStateLeafInput,
  engagementTracking: EngagementTrackingLeafInput,
  source: SourceLeafInput,
  sourceDetail: SourceDetailLeafInput,
  customField: CustomFieldLeafInput,
  event: EventLeafInput,
  order: OrderLeafInput,
}

/** A Segment's Condition: the tree of tests a Contact matches */
model SegmentCondition is ConditionOf<SegmentConditionNode>;

/** A Segment's Condition: the tree of tests a Contact matches */
model SegmentConditionInput is ConditionOf<SegmentConditionNodeInput>;

/** An entry of a Rule's Condition, by `kind`: a Segment's, or a test of a property of the Event
 * that fired the Rule */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union RuleConditionNode {
  group: RuleCondition,
  attribute: AttributeLeaf,
  birthday: BirthdayLeaf,
  tag: TagLeaf,
  channelState: ChannelStateLeaf,
  engagementTracking: EngagementTrackingLeaf,
  source: SourceLeaf,
  sourceDetail: SourceDetailLeaf,
  customField: CustomFieldLeaf,
  event: EventLeaf,
  order: OrderLeaf,
  property: RulePropertyLeaf,
}

/** An entry of a Rule's Condition, by `kind`: a Segment's, or a test of a property of the Event
 * that fired the Rule */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union RuleConditionNodeInput {
  group: RuleConditionInput,
  attribute: AttributeLeafInput,
  birthday: BirthdayLeafInput,
  tag: TagLeafInput,
  channelState: ChannelStateLeafInput,
  engagementTracking: EngagementTrackingLeafInput,
  source: SourceLeafInput,
  sourceDetail: SourceDetailLeafInput,
  customField: CustomFieldLeafInput,
  event: EventLeafInput,
  order: OrderLeafInput,
  property: RulePropertyLeafInput,
}

/** A Rule's Condition: the tree of tests the Contact and the Event that fired the Rule match */
model RuleCondition is ConditionOf<RuleConditionNode>;

/** A Rule's Condition: the tree of tests the Contact and the Event that fired the Rule match */
model RuleConditionInput is ConditionOf<RuleConditionNodeInput>;

/** An entry of a Branch path's Condition, by `kind`: a Rule's, the property test reading the
 * Event the Enrollment began with, and the test of the Enrollment's own message */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BranchConditionNode {
  group: BranchCondition,
  attribute: AttributeLeaf,
  birthday: BirthdayLeaf,
  tag: TagLeaf,
  channelState: ChannelStateLeaf,
  engagementTracking: EngagementTrackingLeaf,
  source: SourceLeaf,
  sourceDetail: SourceDetailLeaf,
  customField: CustomFieldLeaf,
  event: EventLeaf,
  order: OrderLeaf,
  property: BranchPropertyLeaf,
  stepMessage: StepMessageLeaf,
}

/** An entry of a Branch path's Condition, by `kind`: a Rule's, the property test reading the
 * Event the Enrollment began with, and the test of the Enrollment's own message */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union BranchConditionNodeInput {
  group: BranchConditionInput,
  attribute: AttributeLeafInput,
  birthday: BirthdayLeafInput,
  tag: TagLeafInput,
  channelState: ChannelStateLeafInput,
  engagementTracking: EngagementTrackingLeafInput,
  source: SourceLeafInput,
  sourceDetail: SourceDetailLeafInput,
  customField: CustomFieldLeafInput,
  event: EventLeafInput,
  order: OrderLeafInput,
  property: BranchPropertyLeafInput,
  stepMessage: StepMessageLeafInput,
}

/** A Branch path's Condition: the tree of tests the Contact, on its live data when the Enrollment
 * reaches the Branch, the Event the Enrollment began with and the messages the Enrollment was sent
 * match */
model BranchCondition is ConditionOf<BranchConditionNode>;

/** A Branch path's Condition: the tree of tests the Contact, on its live data when the Enrollment
 * reaches the Branch, the Event the Enrollment began with and the messages the Enrollment was sent
 * match */
model BranchConditionInput is ConditionOf<BranchConditionNodeInput>;

/** An entry of a Wait for event's Condition, by `kind`: a Rule's, and the property test reading
 * the Event the Enrollment began with. The test of the Enrollment's own message is a Branch's
 * only: a Wait for event on an open or click waits for one. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WaitForEventConditionNode {
  group: WaitForEventCondition,
  attribute: AttributeLeaf,
  birthday: BirthdayLeaf,
  tag: TagLeaf,
  channelState: ChannelStateLeaf,
  engagementTracking: EngagementTrackingLeaf,
  source: SourceLeaf,
  sourceDetail: SourceDetailLeaf,
  customField: CustomFieldLeaf,
  event: EventLeaf,
  order: OrderLeaf,
  property: WaitForEventPropertyLeaf,
}

/** An entry of a Wait for event's Condition, by `kind`: a Rule's, and the property test reading
 * the Event the Enrollment began with. The test of the Enrollment's own message is a Branch's
 * only: a Wait for event on an open or click waits for one. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WaitForEventConditionNodeInput {
  group: WaitForEventConditionInput,
  attribute: AttributeLeafInput,
  birthday: BirthdayLeafInput,
  tag: TagLeafInput,
  channelState: ChannelStateLeafInput,
  engagementTracking: EngagementTrackingLeafInput,
  source: SourceLeafInput,
  sourceDetail: SourceDetailLeafInput,
  customField: CustomFieldLeafInput,
  event: EventLeafInput,
  order: OrderLeafInput,
  property: WaitForEventPropertyLeafInput,
}

/** A Wait for event's Condition (ADR 0124, ADR 0180): the tree of tests the Contact, on its live
 * data when the awaited Event is handled, and the Event the Enrollment began with match. An Event
 * its matcher matches arrives only when the Condition holds; false and unknown leave the
 * Enrollment waiting. */
model WaitForEventCondition is ConditionOf<WaitForEventConditionNode>;

/** A Wait for event's Condition (ADR 0124, ADR 0180): the tree of tests the Contact, on its live
 * data when the awaited Event is handled, and the Event the Enrollment began with match. An Event
 * its matcher matches arrives only when the Condition holds; false and unknown leave the
 * Enrollment waiting. */
model WaitForEventConditionInput is ConditionOf<WaitForEventConditionNodeInput>;

/** An entry of an Event filter, by `kind`: a test of a property of the one Event the filter is
 * about, of what sent the message a message's System event is about, or a nested group. A test of
 * the Contact is a Rule's, never a filter's (ADR 0133). */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventFilterNode {
  group: EventFilter,
  property: FilterPropertyLeaf,
  sentBy: SentByLeaf,
}

/** An entry of an Event filter, by `kind`: a test of a property of the one Event the filter is
 * about, of what sent the message a message's System event is about, or a nested group. A test of
 * the Contact is a Rule's, never a filter's (ADR 0133). */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union EventFilterNodeInput {
  group: EventFilterInput,
  property: FilterPropertyLeafInput,
  sentBy: SentByLeafInput,
}

/** An Event matcher's filter (ADR 0133): the tests of the Event's own properties it holds. A
 * property the Event lacks, or holds with another type, fails its test, so a `not` over it holds. */
model EventFilter is ConditionOf<EventFilterNode>;

/** An Event matcher's filter (ADR 0133): the tests of the Event's own properties it holds. A
 * property the Event lacks, or holds with another type, fails its test, so a `not` over it holds. */
model EventFilterInput is ConditionOf<EventFilterNodeInput>;

/** A scalar test of the current list element. Omitting the key tests the element itself.
 * Providing a key tests that literal key on an object element. */
model ElementPropertyLeafOf<Test> {
  kind: "property";

  @minLength(1)
  key?: string;

  test: Test;
}

model ElementPropertyLeaf is ElementPropertyLeafOf<PropertyTest>;
model ElementPropertyLeafInput is ElementPropertyLeafOf<PropertyTestInput>;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union ElementFilterNode {
  group: ElementFilter,
  property: ElementPropertyLeaf,
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union ElementFilterNodeInput {
  group: ElementFilterInput,
  property: ElementPropertyLeafInput,
}

/** The tests one list element must pass. The filter can group scalar tests and negate a group. */
model ElementFilter is ConditionOf<ElementFilterNode>;

/** The tests one list element must pass. The filter can group scalar tests and negate a group. */
model ElementFilterInput is ConditionOf<ElementFilterNodeInput>;

/** An entry of a line filter, by `kind`: a test of a key of one line of an Order, or a nested group.
 * A line holds no sender and no Contact, so nothing else is admitted (ADR 0180). */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union LineFilterNode {
  group: LineFilter,
  property: LineFilterPropertyLeaf,
}

/** An entry of a line filter, by `kind`: a test of a key of one line of an Order, or a nested group.
 * A line holds no sender and no Contact, so nothing else is admitted (ADR 0180). */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union LineFilterNodeInput {
  group: LineFilterInput,
  property: LineFilterPropertyLeafInput,
}

/** The filter of an `order` test (ADR 0162, ADR 0180): the Event filter's tests over the keys of one
 * line of an Order. An Order passes when one of its lines matches. */
model LineFilter is ConditionOf<LineFilterNode>;

/** The filter of an `order` test (ADR 0162, ADR 0180): the Event filter's tests over the keys of one
 * line of an Order. An Order passes when one of its lines matches. */
model LineFilterInput is ConditionOf<LineFilterNodeInput>;

/** The tests a Condition's Custom field test takes on a field of one type, each with the
 * operators it takes there; an empty list is a test the type does not take */
model CustomFieldConditionTests {
  /** The operators of a text test */
  text: TextOperator[];

  /** The operators of a number test */
  number: NumberOperator[];

  /** The operators of a moment test */
  moment: MomentOperator[];

  /** Whether it takes the test of the last days */
  withinLast: boolean;

  /** The operators of a presence test */
  presence: PresenceOperator[];
}
