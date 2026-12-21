namespace Sphericon;

/** A Workspace’s physical mailing address in the layout of its country (ADR 0183). */
model PostalAddress {
  /** ISO 3166-1 alpha-2 country code */
  country: string;

  /** First address line */
  line1: string;

  /** Second address line */
  line2?: string;

  /** Third address line */
  line3?: string;

  /** District or neighborhood */
  sublocality?: string;

  /** City or town */
  locality?: string;

  /** Region code where the country lists regions, otherwise its name */
  region?: string;

  /** Postal code */
  postalCode?: string;
}
