// Package bounds is the directory of the value bounds of the TypeSpec contract on the input of a
// domain write (ADR 0107): lengths, ranges, item counts and patterns. It holds no code. Each
// subdirectory is a package <owner>bounds that tools/boundgen generates from the OpenAPI documents
// for the owner that writes the field, the first owner of a group that several check (ADR 0264), so
// a change to one owner's bounds rebuilds that owner and what imports it. The contract stays the one
// place a bound is written. The domain module that owns the field checks each write against the
// constant, whichever driver made it: HTTP and MCP meet the bound twice, in ogen and in the module;
// the CLI, the jobs, the use cases and the other modules meet it in the module. A Go copy of a bound
// does not exist; each package's Owners names who checks each one. A bound of a client's input that
// is not generated never reaches a write, and boundgen.TransportOnly says why.
package bounds
