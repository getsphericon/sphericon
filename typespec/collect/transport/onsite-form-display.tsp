namespace Sphericon;

/** UTM values from the start of the visit. Configured values must all match. */
model FormEntryCampaign {
  source?: string;
  medium?: string;
  campaign?: string;
  term?: string;
  content?: string;
}

model FormResponseContext {
  @maxLength(2048)
  page?: string;

  @maxLength(2048)
  entryReferrer?: string;

  entryCampaign?: FormEntryCampaign;
}
