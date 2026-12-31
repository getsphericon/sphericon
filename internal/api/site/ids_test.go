package site_test

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// eid is the id a fixture row's key has in the frontend's API.
func eid(key int64) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](key) }
