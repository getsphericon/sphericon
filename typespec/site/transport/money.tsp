namespace Sphericon;

// Money is shared by the surfaces that report revenue (ADR 0064), /ui and /api, and only they
// import it: a scalar in scalars.tsp is emitted into every spec.

/** An ISO 4217 alphabetic currency code in capitals, such as `EUR`. Which codes exist is decided
 * by the server, which refuses an unknown one with a reason. */
@pattern("^[A-Z]{3}$")
scalar CurrencyCode extends string;

/** An exact amount of money: a decimal in the main unit of its currency, with all the places ISO 4217
 * gives that currency, such as `1234.00` for USD and `1234` for JPY. It is a string, so no parser
 * reads it as a binary float; the currency is in the same response. Negative when refunds outweigh
 * sales. */
@pattern("^-?\\d+(\\.\\d+)?$")
scalar MoneyAmount extends string;
