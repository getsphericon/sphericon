// The Tag write bodies: /ui and /api take the same input.

namespace Sphericon;

/** Request body for applying a tag to a contact */
@example(#{ name: "vip" })
model ApplyTagInput {
  /** The label to apply; created on first use */
  name: Name;
}

/** Request body for giving one tag to several contacts, or taking it off them */
@example(#{ contactIds: #["1", "2"], name: "vip" })
model SiteContactsTagInput {
  /** The contacts, a page of the list at most. One that is no longer in the workspace is passed over */
  @minItems(1)
  @maxItems(100)
  contactIds: EntityId[];

  /** The label, matched without regard to case */
  name: Name;
}
