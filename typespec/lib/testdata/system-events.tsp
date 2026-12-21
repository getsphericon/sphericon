import "../main.tsp";
import "../system-event-policies.tsp";

using Sphericon;

namespace Fixture;

enum Action {
  delivered: "message.delivered",
  clicked: "message.clicked",
}

@systemEvent(messageDeliveredPolicy)
model Delivery {
  action: Action.delivered;
  channel: "email" | "sms";
}

// expect-next-line: sphericon/system-event-action
@systemEvent(messageDeliveredPolicy)
model Click {
  action: Action.clicked;
  channel: "email" | "sms";
}
