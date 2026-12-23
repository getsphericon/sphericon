# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A trait of an item worth the importer's attention; the contact is stored all the same.`disposable_email`: an address at a throwaway mailbox provider. `role_email`: an address of afunction rather than a person, such as `info@` or `sales@`. `consent_time_in_future`: a consent's`occurredAt` was in the future, so it was dropped and the consent recorded as given now.`keys_name_two_contacts`: the item's new `email` or `phone` is held by another contact, so it wasleft out and the contact keeps its own. `phone_consent_not_carried`: the item replaced a `phone`that had a confirmation and the new number has none, so consent to texts did not move with it andtexts to the contact stop until the new number is confirmed; the item is written, and the oldnumber keeps its confirmation. To avoid it, send `smsConsent` with the new number, or ask theperson to confirm it. A changed `email` raises no such warning.
      ContactBatchWarning = {
        Disposable_email: "disposable_email",
        Role_email: "role_email",
        Consent_time_in_future: "consent_time_in_future",
        Keys_name_two_contacts: "keys_name_two_contacts",
        Phone_consent_not_carried: "phone_consent_not_carried"
      }.freeze
    end
  end
end
