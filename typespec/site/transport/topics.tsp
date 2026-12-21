// The Topic write bodies: /site and /api take them the same way (ADR 0276).

namespace Sphericon;

/** Request body for creating a topic */
@example(#{ name: "Promotions" })
model CreateTopicInput {
  /** The name a person reads when they leave the topic; unique among the workspace's topics that are not archived */
  name: Name;
}

/** Request body for renaming a topic */
@example(#{ name: "Offers and promotions" })
model UpdateTopicInput {
  /** The name a person reads when they leave the topic; unique among the workspace's topics that are not archived */
  name?: Name;
}
