// Package staffpermission names the resource and action pairs granted to Instance Staff.
package staffpermission

import "slices"

// Initial is the complete set granted to the first Staff member (ADR 0226).
func Initial() []Permission { return slices.Clone(permissions) }
