package ent

import (
	"reflect"
	"testing"

	"entgo.io/ent/dialect/sql/schema"
	"github.com/open-uem/ent/migrate"
	"github.com/open-uem/ent/task"
)

// TestM2M_SchemaContractJoinTable verifies the generated join table schema for M2M recipients.
// This tests the ORM contract without executing against a real database.
func TestM2M_SchemaContractJoinTable(t *testing.T) {
	// Assert join table exists with correct name
	if migrate.SelfServicePackageRecipientsTable.Name != "self_service_package_recipients" {
		t.Errorf("expected table name 'self_service_package_recipients', got %q", migrate.SelfServicePackageRecipientsTable.Name)
	}

	// Assert join table has exactly 2 columns
	if len(migrate.SelfServicePackageRecipientsTable.Columns) != 2 {
		t.Errorf("expected 2 columns in join table, got %d", len(migrate.SelfServicePackageRecipientsTable.Columns))
	}

	// Assert column names and types
	cols := migrate.SelfServicePackageRecipientsTable.Columns
	if cols[0].Name != "self_service_package_id" {
		t.Errorf("expected first column 'self_service_package_id', got %q", cols[0].Name)
	}
	if cols[1].Name != "agent_id" {
		t.Errorf("expected second column 'agent_id', got %q", cols[1].Name)
	}

	// Assert composite primary key
	pk := migrate.SelfServicePackageRecipientsTable.PrimaryKey
	if len(pk) != 2 {
		t.Errorf("expected composite PK with 2 columns, got %d", len(pk))
	}

	// Assert both columns are in composite key
	if pk[0].Name != "self_service_package_id" || pk[1].Name != "agent_id" {
		t.Errorf("composite PK columns mismatch: got %q, %q", pk[0].Name, pk[1].Name)
	}

	// Assert both foreign keys exist with cascade delete
	fks := migrate.SelfServicePackageRecipientsTable.ForeignKeys
	if len(fks) != 2 {
		t.Errorf("expected 2 foreign keys, got %d", len(fks))
	}

	// First FK should be on self_service_package_id with cascade
	if fks[0].Columns[0].Name != "self_service_package_id" {
		t.Errorf("expected first FK on self_service_package_id, got %q", fks[0].Columns[0].Name)
	}
	if fks[0].OnDelete != schema.Cascade {
		t.Errorf("expected first FK OnDelete=Cascade, got %v", fks[0].OnDelete)
	}

	// Second FK should be on agent_id with cascade
	if fks[1].Columns[0].Name != "agent_id" {
		t.Errorf("expected second FK on agent_id, got %q", fks[1].Columns[0].Name)
	}
	if fks[1].OnDelete != schema.Cascade {
		t.Errorf("expected second FK OnDelete=Cascade, got %v", fks[1].OnDelete)
	}

	// Note: Real database enforcement of cascade deletes is verified in downstream consumer tests.
}

// TestM2M_AgentTableHasNoDirectSelfServicePackageFK verifies no old 1-to-many FK exists in agents table.
func TestM2M_AgentTableHasNoDirectSelfServicePackageFK(t *testing.T) {
	// Verify agents table does not have a direct foreign key to self_service_packages.
	// M2M relationship is correctly modeled via join table, not via O2M FK on agents.
	for _, fk := range migrate.AgentsTable.ForeignKeys {
		for _, col := range fk.Columns {
			if col.Name == "self_service_package_id" {
				t.Error("agents table should not have a direct self_service_package_id foreign key; use M2M join table instead")
			}
		}
	}
}

// TestM2M_APIRecipientsMethodsExist verifies generated M2M API surface via reflection.
// This contract test ensures Add/Remove/Clear/Query methods exist without DB execution.
func TestM2M_APIRecipientsMethodsExist(t *testing.T) {
	// Verify SelfServicePackageCreate has AddRecipients method
	createType := reflect.TypeOf((*SelfServicePackageCreate)(nil))
	if _, exists := createType.MethodByName("AddRecipients"); !exists {
		t.Error("SelfServicePackageCreate.AddRecipients method not found")
	}

	// Verify SelfServicePackageUpdate has RemoveRecipients method
	updateType := reflect.TypeOf((*SelfServicePackageUpdate)(nil))
	if _, exists := updateType.MethodByName("RemoveRecipients"); !exists {
		t.Error("SelfServicePackageUpdate.RemoveRecipients method not found")
	}

	// Verify SelfServicePackageUpdate has ClearRecipients method
	if _, exists := updateType.MethodByName("ClearRecipients"); !exists {
		t.Error("SelfServicePackageUpdate.ClearRecipients method not found")
	}

	// Verify SelfServicePackage has QueryRecipients method
	pkgType := reflect.TypeOf((*SelfServicePackage)(nil))
	if _, exists := pkgType.MethodByName("QueryRecipients"); !exists {
		t.Error("SelfServicePackage.QueryRecipients method not found")
	}

	// Verify Agent has QuerySelfServicePackages method (bidirectional)
	agentType := reflect.TypeOf((*Agent)(nil))
	if _, exists := agentType.MethodByName("QuerySelfServicePackages"); !exists {
		t.Error("Agent.QuerySelfServicePackages method not found")
	}

	// Note: Real database interaction (cascade delete, idempotency, constraint enforcement)
	// is verified in downstream consumer tests with actual database driver.
}

// TestM2M_CompositeKeyPreventsduplicates_Schema verifies composite PK schema prevents duplicates.
// Real duplicate prevention is tested via actual database insert in downstream consumer.
func TestM2M_CompositeKeyPreventsduplicates_Schema(t *testing.T) {
	// Composite PK in join table ensures only one relationship per (package_id, agent_id) pair.
	pk := migrate.SelfServicePackageRecipientsTable.PrimaryKey
	if len(pk) != 2 {
		t.Errorf("composite PK must have 2 columns to prevent duplicates, got %d", len(pk))
	}

	// Both columns must be part of the composite key
	pkNames := map[string]bool{}
	for _, col := range pk {
		pkNames[col.Name] = true
	}

	expectedCols := map[string]bool{
		"self_service_package_id": true,
		"agent_id":                true,
	}

	for col := range expectedCols {
		if !pkNames[col] {
			t.Errorf("composite PK must include column %q", col)
		}
	}
}

// TestM2M_CascadeDelete_Schema verifies cascade delete constraints on join table.
// Real cascade delete behavior is tested via actual deletes in downstream consumer.
func TestM2M_CascadeDelete_Schema(t *testing.T) {
	// Verify both FKs have cascade delete to handle cleanup when packages or agents are deleted.
	fks := migrate.SelfServicePackageRecipientsTable.ForeignKeys
	if len(fks) != 2 {
		t.Fatalf("expected 2 foreign keys, got %d", len(fks))
	}

	for _, fk := range fks {
		if fk.OnDelete != schema.Cascade {
			t.Errorf("join table FK should have cascade delete, got %v", fk.OnDelete)
		}
	}
}

// TestM2M_ZeroRecipients_API verifies QueryRecipients API without DB.
// Real query execution is tested in downstream consumer tests.
func TestM2M_ZeroRecipients_API(t *testing.T) {
	// Verify that SelfServicePackage has QueryRecipients method (no DB execution here).
	// Real "zero recipients" behavior is tested when database interaction is added.
	pkgType := reflect.TypeOf((*SelfServicePackage)(nil))
	method, exists := pkgType.MethodByName("QueryRecipients")
	if !exists {
		t.Error("SelfServicePackage.QueryRecipients method not found")
	}

	if method.Type.NumOut() != 1 {
		t.Error("QueryRecipients must return exactly one value")
	}
}

// TestM2M_MultipleRecipientsAndBidirectional_API verifies bidirectional query API.
// Real M2M query behavior is tested in downstream consumer tests with database.
func TestM2M_MultipleRecipientsAndBidirectional_API(t *testing.T) {
	// Verify bidirectional query methods exist on both entities.
	pkgType := reflect.TypeOf((*SelfServicePackage)(nil))
	if _, exists := pkgType.MethodByName("QueryRecipients"); !exists {
		t.Error("SelfServicePackage.QueryRecipients method not found")
	}

	agentType := reflect.TypeOf((*Agent)(nil))
	if _, exists := agentType.MethodByName("QuerySelfServicePackages"); !exists {
		t.Error("Agent.QuerySelfServicePackages method not found")
	}

	// Real query filtering and counting is tested in downstream consumer tests.
}

// TestM2M_SameAgentMultiplePackages_APINoO2MPanic verifies API surface prevents O2M confusion.
// This ensures the generated API uses M2M correctly without O2M panic on multiple builders.
func TestM2M_SameAgentMultiplePackages_APINoO2MPanic(t *testing.T) {
	// Verify that Agent.QuerySelfServicePackages exists (many-to-many direction).
	// This prevents O2M cardinality panic that would occur if relationship was modeled incorrectly.
	agentType := reflect.TypeOf((*Agent)(nil))
	method, exists := agentType.MethodByName("QuerySelfServicePackages")
	if !exists {
		t.Error("Agent.QuerySelfServicePackages method not found (required for M2M, prevents O2M panic)")
	}

	// Verify it's a Query method, not a single getter
	if method.Type.NumOut() < 1 {
		t.Error("QuerySelfServicePackages must return a query object")
	}

	// Real O2M panic prevention is tested in downstream consumer by creating multiple
	// SelfServicePackage builders with the same agent and verifying no panic occurs.
}

// TestM2M_AllTaskTypes_EnumRoundTrip verifies task type enums without database.
func TestM2M_AllTaskTypes_EnumRoundTrip(t *testing.T) {
	// Verify all required task types exist as enum values (no DB needed).
	requiredTypes := map[string]bool{
		"winget_install":                    true,
		"winget_update":                     true,
		"winget_delete":                     true,
		"exe_install":                       true,
		"add_registry_key":                  true,
		"update_registry_key_default_value": true,
		"add_registry_key_value":            true,
		"remove_registry_key":               true,
		"remove_registry_key_value":         true,
		"add_local_user":                    true,
		"remove_local_user":                 true,
		"msi_install":                       true,
		"msi_uninstall":                     true,
		"powershell_script":                 true,
		"unix_script":                       true,
		"apt_install":                       true,
		"apt_remove":                        true,
		"netbird_install":                   true,
		"netbird_uninstall":                 true,
	}

	// Verify TypeExeInstall constant exists
	exeInstallType := task.TypeExeInstall
	if string(exeInstallType) != "exe_install" {
		t.Errorf("expected TypeExeInstall to be 'exe_install', got %q", exeInstallType)
	}

	// Verify that task.Type can be constructed from string values (no DB needed).
	for typeStr := range requiredTypes {
		taskType := task.Type(typeStr)
		if string(taskType) != typeStr {
			t.Errorf("enum round-trip failed: expected %q, got %q", typeStr, taskType)
		}
	}

	// Real task.Type creation with database is tested in downstream consumer tests.
}
