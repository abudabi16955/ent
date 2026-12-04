package ent

import (
	"testing"

	"github.com/open-uem/ent/migrate"
	"github.com/open-uem/ent/selfservicepackage"
)

// TestSelfServiceAllFieldContract verifies the generated storage contract of the
// self_service_all flag: a non-null boolean column that defaults to false, so a
// package is never visible to the whole tenant without an explicit decision.
func TestSelfServiceAllFieldContract(t *testing.T) {
	if selfservicepackage.FieldSelfServiceAll != "self_service_all" {
		t.Fatalf("unexpected field name %q", selfservicepackage.FieldSelfServiceAll)
	}
	if selfservicepackage.DefaultSelfServiceAll {
		t.Fatal("self_service_all must default to false")
	}

	var found bool
	for _, c := range migrate.SelfServicePackagesColumns {
		if c.Name != "self_service_all" {
			continue
		}
		found = true
		if c.Nullable {
			t.Error("self_service_all must be NOT NULL")
		}
		if c.Default != false {
			t.Errorf("self_service_all column default = %v, want false", c.Default)
		}
	}
	if !found {
		t.Fatal("self_service_all column missing from migrate schema")
	}
}
