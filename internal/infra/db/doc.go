// Package db opens the database and guards its schema: the connection pools, the goose migrations
// and the checks that a Major upgrade did not skip a release. It builds no application client:
// the wiring does, with the hooks other modules install (internal/app/entclient). Its one client
// is a bare one for the guard's read of the schema state row. It also reads a write's violation
// against the declarations of the table's owner (Declare, Constraints.Write: ADR 0106), narrows
// a prune's delete to one batch (Batch), and gives the application's client its driver, whose
// transactions run work before they commit and hold values bound to them (Driver, Tx: ADR 0241).
package db
