// A Connection's provider id is open (`providers.ID`, #3165): the catalog may name any adapter. These
// are the ids the console itself names; Shopify is the one with no `IntegrationProvider` member,
// which is the closed set of the sending providers.
// No contract value names it: the generated client types a provider id as a plain string.
export const SHOPIFY_PROVIDER_ID = 'shopify'

// A permission an account check reports is open too (an OAuth scope such as `read_orders` is one),
// so the contract types it as a plain string and no generated value names the balance one.
export const ACCOUNT_BALANCE_READ_PERMISSION = 'accountBalanceRead'
