namespace Sphericon;

/** The namespace of a visitor id: the tracker's, or that of the customer data platform whose anonymousId it is (ADR 0236). The same text in two namespaces is two visitors */
enum VisitorNamespace {
  /** The tracker on the customer's site */
  tracker,

  /** Segment */
  segment,

  /** RudderStack */
  rudderstack,
}
