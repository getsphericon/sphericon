// Package inboundadapter names the Inbound adapter an Integration reads its provider's callbacks
// with (ADR 0254): the name its Provider's manifest gives it (ADR 0319). It is a leaf, so the ent
// schema types that column with it.
package inboundadapter

// Adapter is the name of an Inbound adapter as the manifest of the Integration's Provider lists it.
// The app knows no adapter: the manifest's list is its set, so the type is open, and no switch over
// it is exhaustive.
type Adapter string
