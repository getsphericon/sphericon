// Package contactindex names the indexes of the Contacts that more than the schema reads:
// ent/schema declares them from here and the migration generator looks them up by name, so neither
// reads the other (ADR 0102).
package contactindex

// EmailDescending reads a Workspace's Contacts by email Z to A, the ones without an email last.
const EmailDescending = "contacts_workspace_id_email_descending"
