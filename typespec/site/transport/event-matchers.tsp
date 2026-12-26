// The Event matcher of an Automation's goal (ADR 0133), apart from the Automation models so that
// another resource can name Events by it.

import "./channel-state.tsp";
import "./conditions.tsp";
import "./system-event-catalogue.tsp";

namespace Sphericon;

/** System Event actions eligible for Automation goal on at least one Channel. */
@systemEventSelection("goal")
enum AutomationGoalAction {
  ...SystemEventAction,
}

model AutomationGoalSystemSelection {
  kind: "system";
  action: AutomationGoalAction;
  channels?: ChannelStateChannel[];
}

model AutomationGoalSystemSelectionInput is AutomationGoalSystemSelection;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationGoalSelection {
  system: AutomationGoalSystemSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union AutomationGoalSelectionInput {
  system: AutomationGoalSystemSelectionInput,
  customer: CustomerEventSelectionInput,
  instanceActivity: InstanceActivityEventSelectionInput,
}

/** An Event matcher that reaches the Enrollment's goal (ADR 0133). */
model EventMatcher {
  selection: AutomationGoalSelection;
  filter?: EventFilter;
}

model EventMatcherInput {
  selection: AutomationGoalSelectionInput;
  filter?: EventFilterInput;
}
