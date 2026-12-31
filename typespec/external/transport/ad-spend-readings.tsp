namespace Sphericon;

/** Where the reading of a Connection's ad spend stands. */
enum AdSpendReadingState {
  /** The history is being read for the first time. */
  history,

  /** The history is in, and the last 30 days are read anew each day. */
  following,

  /** The read waits for a choice about spend given in the places of `overlap`. */
  overlap,

  /** The Connection takes no calls, so nothing is read. */
  paused,
}

/** What becomes of ad spend given by hand, by file or through the API for the campaigns and days a Connection reads. It holds for the places of `overlap` and for every read from then on, and any other place is asked about. */
enum AdSpendOverlapChoice {
  /** The given spend is deleted as the Connection's comes in, also spend given later. An entry by hand with such a day goes whole. */
  replace,

  /** Both are kept, and are added up. */
  add,
}

/** A place that holds ad spend of the same campaigns and days. */
model AdSpendOverlap {
  /** Who gave it. */
  origin: AdSpendOrigin;

  /** The ad account; null for the rows of none. */
  accountId: string | null;

  /** The first campaigns, by name, or by id where there is none. */
  @maxItems(10)
  @untrusted
  campaigns: string[];

  /** How many campaigns there are beyond those. */
  moreCampaigns: int32;
}

/** The reading of a Connection's ad spend that is turned on. */
model AdSpendReadingSettings {
  /** Where it stands. */
  state: AdSpendReadingState;

  /** When a period was last read whole; null before the first. */
  lastReadAt: Timestamp | null;

  /** When the next read or try is due; null while the reading waits or is paused. */
  nextReadAt: Timestamp | null;

  /** Why the last read failed; null once one succeeds. */
  error: SyncRunErrorCode | null;

  /** While the reading waits for a choice, the first places without one that it met. */
  @maxItems(50)
  overlap: AdSpendOverlap[];
}

/** The reading of a Connection's ad spend. */
@example(#{
  reading: #{
    state: AdSpendReadingState.following,
    lastReadAt: "2026-03-15T09:30:00Z",
    nextReadAt: "2026-03-16T09:30:00Z",
    error: null,
    overlap: #[],
  },
})
model AdSpendReading {
  /** Null while it is not turned on. */
  reading: AdSpendReadingSettings | null;
}

/** A place that spend was given in, as `overlap` names it. */
model AdSpendPlace {
  /** Who gave it. */
  origin: AdSpendOrigin;

  /** The ad account; null for the rows of none. */
  accountId: AdPlatformId | null;
}

/** Request body for settling an overlap of ad spend. */
@example(#{
  places: #[#{ origin: AdSpendOrigin.api, accountId: null }],
  choice: AdSpendOverlapChoice.replace,
})
model SettleAdSpendOverlapInput {
  /** Every place of `overlap` as you read it, in any order. */
  @minItems(1)
  @maxItems(50)
  places: AdSpendPlace[];

  /** What becomes of the given spend. */
  choice: AdSpendOverlapChoice;
}
