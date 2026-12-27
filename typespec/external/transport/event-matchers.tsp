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

/** System Event actions that may be a Result on at least one Channel (ADR 0404): those a goal may
 * name, less every Event about a message. */
@systemEventSelection("result")
enum WorkspaceResultAction {
  ...SystemEventAction,
}

model WorkspaceResultSystemSelection {
  kind: "system";
  action: WorkspaceResultAction;
  channels?: ChannelStateChannel[];
}

model WorkspaceResultSystemSelectionInput is WorkspaceResultSystemSelection;

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WorkspaceResultSelection {
  system: WorkspaceResultSystemSelection,
  customer: CustomerEventSelection,
  instanceActivity: InstanceActivityEventSelection,
}

@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union WorkspaceResultSelectionInput {
  system: WorkspaceResultSystemSelectionInput,
  customer: CustomerEventSelectionInput,
  instanceActivity: InstanceActivityEventSelectionInput,
}

/** The Event matcher of a Result: the Events the Result counts (ADR 0404). */
model ResultMatcher {
  selection: WorkspaceResultSelection;
  filter?: EventFilter;
}

model ResultMatcherInput {
  selection: WorkspaceResultSelectionInput;
  filter?: EventFilterInput;
}
