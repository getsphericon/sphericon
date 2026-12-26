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

/** Request body for applying one tag to every contact the query matches, or removing it from them */
@example(#{ name: "vip" })
model SiteBulkTagInput {
  /** The label, matched without regard to case */
  name: Name;
}

/** The answer to a bulk application or removal of a tag */
model SiteBulkTagStart {
  /** The contacts it reaches: all the query matches, or for a removal those of them that have the tag. With none, nothing starts */
  count: int32;
}

/** A tag and how many of the contacts a query matches have it */
model SiteContactTagCount {
  /** The label */
  name: string;

  /** The contacts that have it */
  count: int32;
}
