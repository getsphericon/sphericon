package testhelper

import "github.com/getsphericon/sphericon/internal/fixtures"

// AcmeConfirmationFrom is a From a confirmation email of Acme may be set up with: an address on
// Acme's verified Sending domain.
const AcmeConfirmationFrom = "hello@" + fixtures.SendingDomainVerifiedDomain
