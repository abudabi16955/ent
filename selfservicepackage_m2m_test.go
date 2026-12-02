package ent

import (
	"context"
	"testing"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"github.com/open-uem/ent/task"
)

// TestM2M_NewPackageZeroRecipients tests that a new package starts with zero recipients.
func TestM2M_NewPackageZeroRecipients(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create a new package
	pkg := client.SelfServicePackage.Create().
		SetName("test-pkg").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		SaveX(ctx)

	// Verify zero recipients
	recipients, err := pkg.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients) != 0 {
		t.Errorf("expected 0 recipients, got %d", len(recipients))
	}
}

// TestM2M_PackageMultipleRecipients tests that a package can have multiple recipients.
func TestM2M_PackageMultipleRecipients(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create agents
	agent1 := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	agent2 := client.Agent.Create().
		SetID("agent-2").
		SetOs("windows").
		SetHostname("host2").
		SaveX(ctx)

	agent3 := client.Agent.Create().
		SetID("agent-3").
		SetOs("windows").
		SetHostname("host3").
		SaveX(ctx)

	// Create package and add recipients
	pkg := client.SelfServicePackage.Create().
		SetName("multi-recipient-pkg").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent1, agent2, agent3).
		SaveX(ctx)

	// Verify 3 recipients
	recipients, err := pkg.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients) != 3 {
		t.Errorf("expected 3 recipients, got %d", len(recipients))
	}
}

// TestM2M_SameAgentMultiplePackages tests that same agent can be recipient of multiple packages (O2M regression).
func TestM2M_SameAgentMultiplePackages(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create agent
	agent := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	// Create multiple packages with same agent as recipient
	pkg1 := client.SelfServicePackage.Create().
		SetName("pkg1").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent).
		SaveX(ctx)

	pkg2 := client.SelfServicePackage.Create().
		SetName("pkg2").
		SetPackageType("exe").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent).
		SaveX(ctx)

	pkg3 := client.SelfServicePackage.Create().
		SetName("pkg3").
		SetPackageType("zip").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent).
		SaveX(ctx)

	// Verify agent is in all 3 packages (should not panic on O2M cardinality)
	packages, err := agent.QuerySelfServicePackages().All(ctx)
	if err != nil {
		t.Fatalf("failed to query packages for agent: %v", err)
	}
	if len(packages) != 3 {
		t.Errorf("expected agent in 3 packages, got %d", len(packages))
	}

	// Verify each package has the agent
	for _, pkgID := range []uuid.UUID{pkg1.ID, pkg2.ID, pkg3.ID} {
		pkg, err := client.SelfServicePackage.Get(ctx, pkgID)
		if err != nil {
			t.Fatalf("failed to get package: %v", err)
		}
		recipients, err := pkg.QueryRecipients().All(ctx)
		if err != nil {
			t.Fatalf("failed to query recipients: %v", err)
		}
		if len(recipients) != 1 {
			t.Errorf("expected 1 recipient in package %s, got %d", pkgID, len(recipients))
		}
	}
}

// TestM2M_BidirectionalQueries tests that both QueryRecipients and QuerySelfServicePackages work.
func TestM2M_BidirectionalQueries(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create agents
	agent1 := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	agent2 := client.Agent.Create().
		SetID("agent-2").
		SetOs("windows").
		SetHostname("host2").
		SaveX(ctx)

	// Create packages
	pkg1 := client.SelfServicePackage.Create().
		SetName("pkg1").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent1, agent2).
		SaveX(ctx)

	pkg2 := client.SelfServicePackage.Create().
		SetName("pkg2").
		SetPackageType("exe").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent1).
		SaveX(ctx)

	// Forward: package -> recipients
	recipients1, err := pkg1.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients1) != 2 {
		t.Errorf("expected 2 recipients in pkg1, got %d", len(recipients1))
	}

	recipients2, err := pkg2.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients for pkg2: %v", err)
	}
	if len(recipients2) != 1 {
		t.Errorf("expected 1 recipient in pkg2, got %d", len(recipients2))
	}

	// Backward: agent -> packages
	pkgsForAgent1, err := agent1.QuerySelfServicePackages().All(ctx)
	if err != nil {
		t.Fatalf("failed to query packages for agent1: %v", err)
	}
	if len(pkgsForAgent1) != 2 {
		t.Errorf("expected agent1 in 2 packages, got %d", len(pkgsForAgent1))
	}

	pkgsForAgent2, err := agent2.QuerySelfServicePackages().All(ctx)
	if err != nil {
		t.Fatalf("failed to query packages for agent2: %v", err)
	}
	if len(pkgsForAgent2) != 1 {
		t.Errorf("expected agent2 in 1 package, got %d", len(pkgsForAgent2))
	}
}

// TestM2M_CompositeKeyPreventsduplicates tests that composite PK prevents duplicate relationships.
func TestM2M_CompositeKeyPreventsduplicates(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create agent and package
	agent := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	pkg := client.SelfServicePackage.Create().
		SetName("pkg1").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		SaveX(ctx)

	// Add agent as recipient multiple times - second add should be idempotent
	_, err = pkg.Update().
		AddRecipients(agent).
		Save(ctx)
	if err != nil {
		t.Fatalf("failed to add recipient: %v", err)
	}

	pkg, err = pkg.Update().
		AddRecipients(agent).
		Save(ctx)
	if err != nil {
		t.Fatalf("failed to add recipient again (should be idempotent): %v", err)
	}

	// Verify only one relationship exists
	recipients, err := pkg.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients) != 1 {
		t.Errorf("expected 1 recipient (composite key prevents duplicate), got %d", len(recipients))
	}
}

// TestM2M_RemoveSingleAndClear tests removing individual relationships and clearing all.
func TestM2M_RemoveSingleAndClear(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create agents
	agent1 := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	agent2 := client.Agent.Create().
		SetID("agent-2").
		SetOs("windows").
		SetHostname("host2").
		SaveX(ctx)

	agent3 := client.Agent.Create().
		SetID("agent-3").
		SetOs("windows").
		SetHostname("host3").
		SaveX(ctx)

	// Create package with 3 recipients
	pkg := client.SelfServicePackage.Create().
		SetName("pkg1").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent1, agent2, agent3).
		SaveX(ctx)

	// Verify 3 recipients
	recipients, err := pkg.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients) != 3 {
		t.Errorf("expected 3 recipients, got %d", len(recipients))
	}

	// Remove single recipient
	pkg, err = pkg.Update().
		RemoveRecipients(agent1).
		Save(ctx)
	if err != nil {
		t.Fatalf("failed to remove recipient: %v", err)
	}

	recipients, err = pkg.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients) != 2 {
		t.Errorf("expected 2 recipients after removing one, got %d", len(recipients))
	}

	// Clear all recipients
	pkg, err = pkg.Update().
		ClearRecipients().
		Save(ctx)
	if err != nil {
		t.Fatalf("failed to clear recipients: %v", err)
	}

	recipients, err = pkg.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients) != 0 {
		t.Errorf("expected 0 recipients after clearing, got %d", len(recipients))
	}
}

// TestM2M_DeletePackagePreservesAgents tests that deleting a package removes join rows but keeps agents.
func TestM2M_DeletePackagePreservesAgents(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create agents
	agent1 := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	agent2 := client.Agent.Create().
		SetID("agent-2").
		SetOs("windows").
		SetHostname("host2").
		SaveX(ctx)

	// Create package with recipients
	pkg := client.SelfServicePackage.Create().
		SetName("pkg1").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent1, agent2).
		SaveX(ctx)

	pkgID := pkg.ID

	// Delete package
	err = client.SelfServicePackage.DeleteOneID(pkgID).Exec(ctx)
	if err != nil {
		t.Fatalf("failed to delete package: %v", err)
	}

	// Verify package is gone
	_, err = client.SelfServicePackage.Get(ctx, pkgID)
	if err == nil {
		t.Error("expected package to be deleted")
	}

	// Verify agents still exist
	agent1Check, err := client.Agent.Get(ctx, "agent-1")
	if err != nil {
		t.Fatalf("agent1 should still exist: %v", err)
	}
	if agent1Check == nil {
		t.Error("agent1 is nil after package deletion")
	}

	agent2Check, err := client.Agent.Get(ctx, "agent-2")
	if err != nil {
		t.Fatalf("agent2 should still exist: %v", err)
	}
	if agent2Check == nil {
		t.Error("agent2 is nil after package deletion")
	}

	// Verify join rows are gone
	pkgsForAgent1, err := agent1.QuerySelfServicePackages().All(ctx)
	if err != nil {
		t.Fatalf("failed to query packages for agent1: %v", err)
	}
	if len(pkgsForAgent1) != 0 {
		t.Errorf("expected 0 packages for agent1 after package deletion, got %d", len(pkgsForAgent1))
	}

	pkgsForAgent2, err := agent2.QuerySelfServicePackages().All(ctx)
	if err != nil {
		t.Fatalf("failed to query packages for agent2: %v", err)
	}
	if len(pkgsForAgent2) != 0 {
		t.Errorf("expected 0 packages for agent2 after package deletion, got %d", len(pkgsForAgent2))
	}
}

// TestM2M_DeleteAgentPreservesPackages tests that deleting an agent removes join rows but keeps packages.
func TestM2M_DeleteAgentPreservesPackages(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Create agents
	agent1 := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	agent2 := client.Agent.Create().
		SetID("agent-2").
		SetOs("windows").
		SetHostname("host2").
		SaveX(ctx)

	// Create packages with recipients
	pkg1 := client.SelfServicePackage.Create().
		SetName("pkg1").
		SetPackageType("msi").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent1, agent2).
		SaveX(ctx)

	pkg2 := client.SelfServicePackage.Create().
		SetName("pkg2").
		SetPackageType("exe").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent1).
		SaveX(ctx)

	_ = pkg2 // used below

	// Delete agent1
	err = client.Agent.DeleteOneID("agent-1").Exec(ctx)
	if err != nil {
		t.Fatalf("failed to delete agent: %v", err)
	}

	// Verify agent1 is gone
	_, err = client.Agent.Get(ctx, "agent-1")
	if err == nil {
		t.Error("expected agent1 to be deleted")
	}

	// Verify packages still exist
	pkg1Check, err := client.SelfServicePackage.Get(ctx, pkg1.ID)
	if err != nil {
		t.Fatalf("pkg1 should still exist: %v", err)
	}
	if pkg1Check == nil {
		t.Error("pkg1 is nil after agent deletion")
	}

	pkg2Check, err := client.SelfServicePackage.Get(ctx, pkg2.ID)
	if err != nil {
		t.Fatalf("pkg2 should still exist: %v", err)
	}
	if pkg2Check == nil {
		t.Error("pkg2 is nil after agent deletion")
	}

	// Verify agent2 still exists and is still in pkg1
	agent2Check, err := client.Agent.Get(ctx, "agent-2")
	if err != nil {
		t.Fatalf("agent2 should still exist: %v", err)
	}

	pkgsForAgent2, err := agent2Check.QuerySelfServicePackages().All(ctx)
	if err != nil {
		t.Fatalf("failed to query packages for agent2: %v", err)
	}
	if len(pkgsForAgent2) != 1 {
		t.Errorf("expected agent2 in 1 package, got %d", len(pkgsForAgent2))
	}

	// Verify join rows for agent1 are gone
	recipients1, err := pkg1.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients for pkg1: %v", err)
	}
	if len(recipients1) != 1 {
		t.Errorf("expected 1 recipient in pkg1 after agent1 deletion, got %d", len(recipients1))
	}

	recipients2, err := pkg2.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients for pkg2: %v", err)
	}
	if len(recipients2) != 0 {
		t.Errorf("expected 0 recipients in pkg2 after agent1 deletion, got %d", len(recipients2))
	}
}

// TestM2M_AllTaskTypes tests round-trip of all existing task.Type values including exe_install.
func TestM2M_AllTaskTypes(t *testing.T) {
	drv, err := sql.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		t.Fatalf("failed to open sqlite3: %v", err)
	}
	defer drv.Close()

	client := NewClient(Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	taskTypes := []string{
		"winget_install",
		"winget_update",
		"winget_delete",
		"exe_install",
		"add_registry_key",
		"update_registry_key_default_value",
		"add_registry_key_value",
		"remove_registry_key",
		"remove_registry_key_value",
		"add_local_user",
		"remove_local_user",
		"msi_install",
		"msi_uninstall",
		"powershell_script",
		"unix_script",
		"apt_install",
		"apt_remove",
		"netbird_install",
		"netbird_uninstall",
	}

	agent := client.Agent.Create().
		SetID("agent-1").
		SetOs("windows").
		SetHostname("host1").
		SaveX(ctx)

	for _, taskTypeStr := range taskTypes {
		tsk := client.Task.Create().
			SetName(taskTypeStr).
			SetType(task.Type(taskTypeStr)).
			SaveX(ctx)

		if tsk.Type != task.Type(taskTypeStr) {
			t.Errorf("expected task type %s, got %s", taskTypeStr, tsk.Type)
		}
	}

	// Verify exe_install is accepted as valid enum value
	exeTask := client.Task.Create().
		SetName("exe_install_test").
		SetType(task.TypeExeInstall).
		SaveX(ctx)

	if exeTask.Type != task.TypeExeInstall {
		t.Errorf("expected exe_install task type, got %s", exeTask.Type)
	}

	// Verify package can have recipients
	pkg := client.SelfServicePackage.Create().
		SetName("test-pkg").
		SetPackageType("exe").
		SetSourceType("upload").
		SetExecutionContext("system").
		AddRecipients(agent).
		SaveX(ctx)

	recipients, err := pkg.QueryRecipients().All(ctx)
	if err != nil {
		t.Fatalf("failed to query recipients: %v", err)
	}
	if len(recipients) != 1 {
		t.Errorf("expected 1 recipient, got %d", len(recipients))
	}
}
