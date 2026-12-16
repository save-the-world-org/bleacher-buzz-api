package store

// The admin allowlist is NOT a file on the data volume.
//
// The roster is team data that coaches rewrite whole all season; the
// allowlist is access control that changes twice a year and decides who may
// do that rewriting. The api can write anything on its volume, so a list kept
// there would be one the app could change about itself. It comes instead from
// the api's secret variables ADMIN_EMAILS and ADMIN_DOMAINS, read once at
// start (cmd/bleacher-buzz-api): changing who is an admin is changing that
// secret, which rolls the pods, and never something a request can do.

import (
	"context"

	"github.com/save-the-world-org/bleacher-buzz-api/internal/roster"
)

// Admins is the Google sign-in allowlist, fixed for the life of the process.
// Read-only by construction: there is no Put.
type Admins struct {
	list roster.AdminList
}

// NewAdmins serves list, from roster.ParseAdminList.
func NewAdmins(list roster.AdminList) *Admins {
	return &Admins{list: list}
}

// GetAdmins returns the allowlist. An empty one allows nobody, the safe
// direction to fail.
func (a *Admins) GetAdmins(context.Context) (roster.AdminList, error) {
	return a.list, nil
}
