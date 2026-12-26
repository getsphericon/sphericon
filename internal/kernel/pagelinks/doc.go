// Package pagelinks builds the links of the app's pages, generated from the SPA's route tree by
// tools/pagegen (mise run generate): one function per route of src/edition/routeTree.gen.ts, named after
// its path, so a mail or a redirect links to a page the SPA serves, and a page renamed or removed
// in src/routes fails the build of every link to it.
package pagelinks
