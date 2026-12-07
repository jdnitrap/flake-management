package core

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestPreviewHostFeature(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", sampleComputers)
	prev, err := s.PreviewHostFeature("demo1", "openssh", true)
	ok(t, err)
	if prev.Before == prev.After {
		t.Fatal("expected change")
	}
	if !strings.Contains(prev.Diff, "+") || !strings.Contains(prev.After, "features.openssh") {
		t.Fatalf("diff/after: %q / %q", prev.Diff, prev.After)
	}
	c, _, _ := s.Read("modules/computers.nix")
	if c != sampleComputers {
		t.Fatal("preview must not write")
	}
}

func TestHostTagsExpand(t *testing.T) {
	s := NewService(newRepo(t))
	ok(t, s.SetAllHostTags(HostTags{"ilenovo": {"lab", "prod"}, "demo1": {"lab"}}))
	hosts, err := s.HostsByTag("lab")
	ok(t, err)
	if len(hosts) != 2 {
		t.Fatalf("hosts: %v", hosts)
	}
	exp, err := s.ExpandColmenaTargets([]string{"@lab", "solo", "@fleet"})
	ok(t, err)
	if !contains(exp, "ilenovo") || !contains(exp, "demo1") || !contains(exp, "solo") || !contains(exp, "@fleet") {
		t.Fatalf("expand: %v", exp)
	}
}

func TestMaintenanceWindow(t *testing.T) {
	s := NewService(newRepo(t))
	s.Jobs.DataDir = t.TempDir()
	now := time.Now()
	wd := strings.ToLower(now.Weekday().String())
	ok(t, s.SetMaintenance(MaintenanceConfig{
		Enabled: true,
		Windows: []MaintenanceWindow{{Weekday: wd, StartHour: 0, EndHour: 23}},
	}))
	info, err := s.GetMaintenance()
	ok(t, err)
	if !info.Active {
		t.Fatalf("expected active: %+v", info)
	}
	ok(t, s.RefuseOutsideMaintenance(false))

	ok(t, s.SetMaintenance(MaintenanceConfig{
		Enabled: true,
		Windows: []MaintenanceWindow{{Weekday: wd, StartHour: (now.Hour() + 5) % 24, EndHour: (now.Hour() + 6) % 24}},
	}))
	isErr(t, s.RefuseOutsideMaintenance(false), ErrConflict)
	ok(t, s.RefuseOutsideMaintenance(true))
}

func TestOlympusMigratePlanAndRun(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutOlympus
	write(t, s.Repo, "hosts/pi/managed.json", `{"packages":[]}`+"\n")
	write(t, s.Repo, "modules/managed.json", `{"packages":[]}`+"\n")
	write(t, s.Repo, "modules/fleet/media/managed.json", `{"packages":[]}`+"\n")

	steps, err := s.PlanOlympusImport()
	ok(t, err)
	if len(steps) < 3 {
		t.Fatalf("steps: %v", steps)
	}
	done, err := s.RunOlympusImport()
	ok(t, err)
	if len(done) < 3 {
		t.Fatalf("done: %v", done)
	}
	if _, err := s.Repo.root.Stat("manager/hosts/pi/managed.json"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Repo.root.Stat("manager/apply.nix"); err != nil {
		t.Fatal(err)
	}
}

func TestFeatureSecretsMissing(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	s.Jobs.DataDir = t.TempDir()
	write(t, s.Repo, "modules/computers.nix", sampleComputers)
	ok(t, s.SetBindings(FeatureSecretsBindings{"openssh": {"host-key", "extra"}}))
	dir := t.TempDir()
	s.MeshSecrets = OpenMeshSecrets(dir)
	ok(t, s.MeshSecrets.PutSecret("common", "", "host-key", "v"))
	missing, err := s.MissingSecrets("ilenovo")
	ok(t, err)
	if len(missing) != 1 || missing[0] != "extra" {
		t.Fatalf("missing: %v", missing)
	}
}

func TestMeshTokenExpiryMeta(t *testing.T) {
	m := OpenMeshSecrets(t.TempDir())
	ok(t, m.PutToken("ilenovo", "tok", time.Now().UTC().Add(24*time.Hour)))
	st := m.Status()
	if !contains(st.ExpiringSoon, "ilenovo") {
		t.Fatalf("status: %+v", st)
	}
	ok(t, m.PutToken("old", "tok", time.Now().UTC().Add(-time.Hour)))
	st = m.Status()
	if !contains(st.Expired, "old") {
		t.Fatalf("expired: %+v", st)
	}
}

func TestEvalStatsAndOpsHealth(t *testing.T) {
	s := NewService(newRepo(t))
	st := s.Jobs.EvalStats()
	if st.Sampled != 0 {
		t.Fatalf("%+v", st)
	}
	h := s.OpsHealth(context.Background())
	if len(h.DNS) == 0 || len(h.Substituters) == 0 {
		t.Fatalf("%+v", h)
	}
}

func TestColmenaRollbackValidation(t *testing.T) {
	s := NewService(newRepo(t))
	ctx := context.Background()
	_, err := s.Jobs.Submit(ctx, JobRequest{Kind: "colmena", Action: "rollback", Targets: []string{"web"}})
	isErr(t, err, ErrInvalid)
	_, err = s.Jobs.Submit(ctx, JobRequest{Kind: "colmena", Action: "rollback", Commit: "abc", Targets: []string{"web"}})
	isErr(t, err, ErrInvalid)
	j, err := s.Jobs.Submit(ctx, JobRequest{Kind: "colmena", Action: "rollback", Commit: "abcdef0", Targets: []string{"web"}})
	ok(t, err)
	if j.Req.Action != "rollback" || j.Req.Commit != "abcdef0" {
		t.Fatalf("%+v", j.Req)
	}
}

func TestUnifiedDiff(t *testing.T) {
	d := unifiedDiff("f", "a\nb\nc\n", "a\nx\nc\n")
	if !strings.Contains(d, "-b") || !strings.Contains(d, "+x") {
		t.Fatalf("%q", d)
	}
}
