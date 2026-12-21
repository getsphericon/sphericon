using TypeSpec.Http;

namespace Sphericon;

/** A field of a Postal address, apart from the country that chooses its format (ADR 0183). */
enum PostalAddressField {
  line1,
  line2,
  line3,
  sublocality,
  locality,
  region,
  postalCode,
}

/** A country known to the address formats, named in the console's language. */
model PostalAddressCountry {
  code: CountryCode;
  name: string;
}

/** The countries a sender may choose from. */
model PostalAddressCountries {
  items: PostalAddressCountry[];
}

/** A region in the country's list. The code is the value saved in the address. */
model PostalAddressRegion {
  code: string;
  name: string;
}

/** The country's Postal address format, or the default layout for a country without its own. */
model PostalAddressFormat {
  /** Fields in the order they appear in the layout. */
  fields: PostalAddressField[];

  /** Fields needed to save the address, including its first line in every country. */
  required: PostalAddressField[];

  /** Empty for a country without a region list. */
  regions: PostalAddressRegion[];

  /** The full pattern for the country's postal code, when one is known. */
  postalCodePattern?: string;
}

@tag("Site Postal Address Formats")
// The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/postal-address-formats")
namespace SitePostalAddressFormats {
  /** The countries available for a Postal address. */
  @get
  op listCountries(): PostalAddressCountries | SiteErrorResponse;

  /** The chosen country's Postal address format. An unknown country answers 404. */
  @get
  @route("/{country}")
  op get(@path country: CountryCode): PostalAddressFormat | SiteErrorResponse;
}
