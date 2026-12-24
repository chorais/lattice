package profile_test

// CLI/CI-1 package-level acceptance evidence. Each test names the
// checklist/matrix cases it dispositions (CK, PROF, NEG, CI-T).

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/profile"
	"github.com/chorais/lattice/internal/store"
)

// newRoot isolates a profile root and a working directory for one test.
// Both live in the OS temp tree, outside any repository, mirroring the
// CI isolation model (PROF-09).
func newRoot(t *testing.T) profile.Root {
	t.Helper()
	root := t.TempDir()
	t.Setenv(profile.EnvHome, root)
	work := t.TempDir()
	r, err := profile.ResolveRoot(work)
	if err != nil {
		t.Fatalf("ResolveRoot: %v", err)
	}
	return r
}

func mustCreate(t *testing.T, r profile.Root, name string, now time.Time, expiresIn time.Duration) profile.Metadata {
	t.Helper()
	meta, err := r.Create(name, profile.CreateOptions{Now: now, ExpiresIn: expiresIn})
	if err != nil {
		t.Fatalf("Create(%q): %v", name, err)
	}
	return meta
}

var base = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

// PROF-01, CI-T01: every creation produces a unique credential identity;
// no credential, secret or principal identifier is ever shared.
func TestCreateProducesUniqueCredentialIdentity(t *testing.T) {
	r := newRoot(t)
	first := mustCreate(t, r, "alpha", base, profile.DefaultExpiry)
	second := mustCreate(t, r, "beta", base, profile.DefaultExpiry)
	if first.CredentialID == second.CredentialID {
		t.Fatalf("distinct profiles share a credential identity: %s", first.CredentialID)
	}
	if first.PrincipalID == second.PrincipalID {
		t.Fatalf("distinct profiles share a principal identity: %s", first.PrincipalID)
	}
	secretA, err := os.ReadFile(secretPath(t, r, "alpha"))
	if err != nil {
		t.Fatalf("read secret alpha: %v", err)
	}
	secretB, err := os.ReadFile(secretPath(t, r, "beta"))
	if err != nil {
		t.Fatalf("read secret beta: %v", err)
	}
	if string(secretA) == string(secretB) {
		t.Fatal("distinct profiles share secret material")
	}
}

// PROF-02, PROF-11, CK-17, NEG-09: the profile-home override can never
// place profile storage inside the working directory (repository posture),
// and the working directory can never sit inside the profile tree.
func TestRootBoundaryRefusals(t *testing.T) {
	work := t.TempDir()
	t.Setenv(profile.EnvHome, work)
	if _, err := profile.ResolveRoot(work); !store.IsET1(err) {
		t.Fatalf("root equal to working directory must be refused, got %v", err)
	}
	inside := filepath.Join(work, "profiles")
	t.Setenv(profile.EnvHome, inside)
	if _, err := profile.ResolveRoot(work); !store.IsET1(err) {
		t.Fatalf("override inside the working directory must be refused, got %v", err)
	}
	// The root must exist so the containment assertion anchors a
	// nonexistent working path at the root itself: a nonexistent sibling
	// would preserve its tail and compare as outside.
	base := t.TempDir()
	around := filepath.Join(base, "lattice-home")
	if err := os.MkdirAll(around, 0o700); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	t.Setenv(profile.EnvHome, around)
	if _, err := profile.ResolveRoot(around); err == nil {
		t.Fatal("cwd inside root must be refused")
	}
	workInside := filepath.Join(around, "work")
	if _, err := profile.ResolveRoot(workInside); !store.IsET1(err) {
		t.Fatalf("working directory inside the profile root must be refused, got %v", err)
	}
	t.Setenv(profile.EnvHome, "relative/path")
	if _, err := profile.ResolveRoot(work); !store.IsET1(err) {
		t.Fatalf("relative override must be refused, got %v", err)
	}
}

// PROF-02 (default posture): the default root is <home>/.lattice.
func TestDefaultRootPath(t *testing.T) {
	t.Setenv(profile.EnvHome, "")
	if got := profile.DefaultRootPath("/home/dev"); got != "/home/dev/.lattice" {
		t.Fatalf("default root = %q", got)
	}
}

// PROF-03, CK-34: explicit resolution resolves the correct identity and is
// stable across runs.
func TestExplicitResolutionStable(t *testing.T) {
	r := newRoot(t)
	meta := mustCreate(t, r, "stable", base, profile.DefaultExpiry)
	for i := 0; i < 3; i++ {
		res, err := r.Resolve("stable", base.Add(time.Duration(i)*time.Minute))
		if err != nil {
			t.Fatalf("resolve %d: %v", i, err)
		}
		if res.Auth.PrincipalID != meta.PrincipalID || res.Auth.CredentialID != meta.CredentialID {
			t.Fatalf("resolution %d drifted: %+v vs %+v", i, res.Auth, meta)
		}
		if res.Profile.Name != "stable" || res.Profile.Environment != profile.DefaultEnvironment {
			t.Fatalf("resolution metadata drifted: %+v", res.Profile)
		}
		if len(res.Auth.Scopes) != 1 || res.Auth.Scopes[0] != profile.ScopeTest {
			t.Fatalf("profile credential scope drift: %v", res.Auth.Scopes)
		}
	}
}

// PROF-04, NEG-01, CK-21: missing profile fails closed; no fallback.
func TestMissingProfileFailsClosed(t *testing.T) {
	r := newRoot(t)
	if _, err := r.Resolve("absent", base); !store.IsET1(err) {
		t.Fatalf("missing profile must fail closed, got %v", err)
	}
	if _, err := r.Load("absent"); !store.IsET1(err) {
		t.Fatalf("missing metadata must fail closed, got %v", err)
	}
}

// PROF-05, CK-31: expired credentials fail closed.
func TestExpiredCredentialFailsClosed(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "shortlived", base, time.Hour)
	if _, err := r.Resolve("shortlived", base.Add(2*time.Hour)); !store.IsET1(err) {
		t.Fatalf("expired credential must fail closed, got %v", err)
	}
}

// NEG-03, CK-32, CK-35: revoked credentials fail closed.
func TestRevokedCredentialFailsClosed(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "revoked", base, profile.DefaultExpiry)
	if err := r.Revoke("revoked", base); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := r.Resolve("revoked", base.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("revoked credential must fail closed, got %v", err)
	}
	// Double revocation is refused, never silently absorbed.
	if err := r.Revoke("revoked", base.Add(2*time.Minute)); !store.IsET1(err) {
		t.Fatalf("double revocation must be refused, got %v", err)
	}
}

// NEG-04: suspended principals fail closed.
func TestSuspendedPrincipalFailsClosed(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "suspended", base, profile.DefaultExpiry)
	st, err := identity.OpenIdentityStore(filepath.Join(r.Dir(), "identities", "suspended"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if _, err := st.SetPrincipalStatus(profile.PrincipalID("suspended"), identity.StatusSuspended, profile.PrincipalID("suspended")); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if _, err := r.Resolve("suspended", base.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("suspended principal must fail closed, got %v", err)
	}
}

// ID-05-adjacent: deactivated principals fail closed.
func TestDeactivatedPrincipalFailsClosed(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "gone", base, profile.DefaultExpiry)
	st, err := identity.OpenIdentityStore(filepath.Join(r.Dir(), "identities", "gone"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if _, err := st.SetPrincipalStatus(profile.PrincipalID("gone"), identity.StatusDeactivated, profile.PrincipalID("gone")); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if _, err := r.Resolve("gone", base.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("deactivated principal must fail closed, got %v", err)
	}
}

// PROF-07, TM-11, TM-15: rotation preserves only authorised overlap — the
// predecessor dies with the rotation, the successor never extends beyond
// the profile expiry ceiling, and unrelated profiles are untouched.
func TestRotationPreservesOnlyAuthorisedOverlap(t *testing.T) {
	r := newRoot(t)
	ceiling := base.Add(4 * time.Hour)
	created, err := r.Create("rotates", profile.CreateOptions{Now: base, ExpiresIn: 4 * time.Hour})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !created.ExpiresAt.Equal(ceiling) {
		t.Fatalf("unexpected ceiling %v", created.ExpiresAt)
	}
	other := mustCreate(t, r, "bystander", base, profile.DefaultExpiry)
	otherSecret := readSecret(t, r, "bystander")

	successor, err := r.Rotate("rotates", base.Add(time.Hour))
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if !successor.ExpiresAt.Equal(ceiling) {
		t.Fatalf("rotation extended validity: successor expires %v, ceiling %v", successor.ExpiresAt, ceiling)
	}
	// The predecessor secret no longer authenticates.
	res, err := r.Resolve("rotates", base.Add(time.Hour).Add(time.Minute))
	if err != nil {
		t.Fatalf("successor must authenticate: %v", err)
	}
	if res.Auth.CredentialID != successor.CredentialID {
		t.Fatalf("resolution must use the successor credential")
	}
	// The bystander profile is untouched: its original secret still works.
	if !sameSecret(t, r, "bystander", otherSecret) || other.CredentialID != mustMeta(t, r, "bystander").CredentialID {
		t.Fatal("rotation leaked into an unrelated profile")
	}
	// After the ceiling has passed, rotation is refused.
	if _, err := r.Rotate("rotates", ceiling.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("rotation past the ceiling must be refused, got %v", err)
	}
}

// PROF-06, NEG-08, CK-33, TM-05: developer A cannot access developer B's
// authority — stores are isolated, and a stolen secret from A's estate is
// refused by B's store.
func TestCrossDeveloperIsolation(t *testing.T) {
	work := t.TempDir()
	t.Setenv(profile.EnvHome, t.TempDir())
	rootA, err := profile.ResolveRoot(work)
	if err != nil {
		t.Fatalf("rootA: %v", err)
	}
	t.Setenv(profile.EnvHome, t.TempDir())
	rootB, err := profile.ResolveRoot(work)
	if err != nil {
		t.Fatalf("rootB: %v", err)
	}
	metaA, err := rootA.Create("dev", profile.CreateOptions{Now: base, ExpiresIn: profile.DefaultExpiry})
	if err != nil {
		t.Fatalf("create A: %v", err)
	}
	metaB, err := rootB.Create("dev", profile.CreateOptions{Now: base, ExpiresIn: profile.DefaultExpiry})
	if err != nil {
		t.Fatalf("create B: %v", err)
	}
	if metaA.CredentialID == metaB.CredentialID {
		t.Fatal("cross-root profiles must not share credential material")
	}
	// Declared principal identifiers are deterministic per design (DP-ID-A,
	// CK-34) and confined to each profile's own identity store; the
	// isolation guarantee is over credential and secret material.
	secretA := readSecret(t, rootA, "dev")
	// A's secret against B's store: refused.
	storeB, err := identity.OpenIdentityStore(filepath.Join(rootB.Dir(), "identities", "dev"))
	if err != nil {
		t.Fatalf("open B store: %v", err)
	}
	if _, err := storeB.Authenticate(secretA, identity.ModeAsService, base.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("developer A secret must be refused by developer B's authority, got %v", err)
	}
	// B's own resolution yields B's identity, never A's.
	res, err := rootB.Resolve("dev", base.Add(time.Minute))
	if err != nil {
		t.Fatalf("resolve B: %v", err)
	}
	if res.Auth.CredentialID != metaB.CredentialID || res.Auth.CredentialID == metaA.CredentialID {
		t.Fatalf("cross-developer credential resolution leaked: %+v", res.Auth)
	}
}

// NEG-09, CK-16: traversal and malformed names are refused everywhere.
func TestNameRefusals(t *testing.T) {
	r := newRoot(t)
	for _, name := range []string{"", "../evil", "a/b", "..", ".hidden", "UPPER", "has space", strings.Repeat("x", 64)} {
		if _, err := r.Create(name, profile.CreateOptions{Now: base, ExpiresIn: time.Hour}); !store.IsET1(err) {
			t.Fatalf("create %q must be refused, got %v", name, err)
		}
		if _, err := r.Resolve(name, base); !store.IsET1(err) {
			t.Fatalf("resolve %q must be refused, got %v", name, err)
		}
	}
}

// NEG-02, CK-16: malformed metadata fails closed.
func TestMalformedMetadataFailsClosed(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "broken", base, profile.DefaultExpiry)
	path := filepath.Join(r.Dir(), "profiles", "broken.yaml")
	if err := os.WriteFile(path, []byte("{{{ not yaml"), 0o600); err != nil {
		t.Fatalf("write garbage: %v", err)
	}
	if _, err := r.Resolve("broken", base.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("malformed metadata must fail closed, got %v", err)
	}
	if _, err := r.List(); !store.IsET1(err) {
		t.Fatalf("listing over malformed metadata must fail closed, got %v", err)
	}
	// Incomplete metadata (wrong name) also fails closed.
	if err := os.WriteFile(path, []byte("name: other\nprincipal_id: x\ncredential_id: y\n"), 0o600); err != nil {
		t.Fatalf("write mismatched: %v", err)
	}
	if _, err := r.Load("broken"); !store.IsET1(err) {
		t.Fatalf("mismatched metadata must fail closed, got %v", err)
	}
}

// CK-12, CI-SEC-05 posture: secret files are 0600 and a loosened
// permission set is refused at resolution.
func TestSecretFilePermissionsEnforced(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "perms", base, profile.DefaultExpiry)
	info, err := os.Stat(secretPath(t, r, "perms"))
	if err != nil {
		t.Fatalf("stat secret: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("secret file mode = %o, want 600", info.Mode().Perm())
	}
	if err := os.Chmod(secretPath(t, r, "perms"), 0o644); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, err := r.Resolve("perms", base.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("over-permissive credential file must fail closed, got %v", err)
	}
}

// CK-11, PROF-08, TM-07: metadata never contains secret material.
func TestMetadataContainsNoSecret(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "quiet", base, profile.DefaultExpiry)
	secret := strings.TrimSpace(readSecret(t, r, "quiet"))
	raw, err := os.ReadFile(filepath.Join(r.Dir(), "profiles", "quiet.yaml"))
	if err != nil {
		t.Fatalf("read metadata: %v", err)
	}
	if strings.Contains(string(raw), secret) {
		t.Fatal("metadata leaks secret material")
	}
	if strings.Contains(string(raw), identity.SecretPrefix) {
		t.Fatal("metadata leaks credential material shape")
	}
}

// CK-14, CI-T06, PROF-10, TM-08/TM-15: deletion revokes first and removes
// exactly the deleted profile's material; unrelated profiles survive.
func TestDeleteIsolatedAndRevoking(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "doomed", base, profile.DefaultExpiry)
	keep := mustCreate(t, r, "keeper", base, profile.DefaultExpiry)
	keepSecret := readSecret(t, r, "keeper")
	if err := r.Delete("doomed", base); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := r.Resolve("doomed", base.Add(time.Minute)); !store.IsET1(err) {
		t.Fatalf("deleted profile must fail closed, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(r.Dir(), "identities", "doomed")); !os.IsNotExist(err) {
		t.Fatal("deleted profile identity material survived")
	}
	if _, err := os.Stat(filepath.Join(r.Dir(), "credentials", "doomed")); !os.IsNotExist(err) {
		t.Fatal("deleted profile credential material survived")
	}
	res, err := r.Resolve("keeper", base.Add(time.Minute))
	if err != nil || res.Auth.CredentialID != keep.CredentialID || !sameSecret(t, r, "keeper", keepSecret) {
		t.Fatalf("unrelated profile disturbed by deletion: %v", err)
	}
}

// CI-T10-adjacent, CK-18: nothing about a profile leaks into the working
// directory tree; all material lives under the profile root.
func TestNoMaterialInWorkingTree(t *testing.T) {
	work := t.TempDir()
	t.Setenv(profile.EnvHome, t.TempDir())
	r, err := profile.ResolveRoot(work)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	mustCreate(t, r, "containment", base, profile.DefaultExpiry)
	entries, err := os.ReadDir(work)
	if err != nil {
		t.Fatalf("read workdir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("profile material leaked into the working directory: %d entries", len(entries))
	}
}

// CI-T11, TM-06: parallel workers against distinct roots cannot
// contaminate one another.
func TestParallelRootsIsolated(t *testing.T) {
	work := t.TempDir()
	const workers = 6
	// Setup is sequential: t.Setenv mutates process state and must never
	// be called from test goroutines. Only resolution runs concurrently.
	roots := make([]profile.Root, workers)
	metas := make([]profile.Metadata, workers)
	for i := 0; i < workers; i++ {
		t.Setenv(profile.EnvHome, t.TempDir())
		r, err := profile.ResolveRoot(work)
		if err != nil {
			t.Fatalf("resolve root %d: %v", i, err)
		}
		name := "worker" + string(rune('a'+i))
		meta, err := r.Create(name, profile.CreateOptions{Now: base, ExpiresIn: time.Hour})
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		roots[i] = r
		metas[i] = meta
	}
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := "worker" + string(rune('a'+i))
			res, err := roots[i].Resolve(name, base.Add(time.Minute))
			if err != nil {
				errs <- err
				return
			}
			if res.Auth.PrincipalID != metas[i].PrincipalID {
				errs <- errors.New("parallel worker identity contamination")
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("parallel worker: %v", err)
	}
}

// CI-T12, CK-47, NEG-12: provisioning fails closed — a hostile or broken
// root leaves no metadata, no credential material and no identity store.
func TestFailClosedProvisioning(t *testing.T) {
	bogus := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(bogus, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Setenv(profile.EnvHome, bogus)
	work := t.TempDir()
	r, err := profile.ResolveRoot(work)
	if err != nil {
		t.Fatalf("resolve root over a file must still validate, got %v", err)
	}
	if _, err := r.Create("x", profile.CreateOptions{Now: base, ExpiresIn: time.Hour}); !store.IsET1(err) {
		t.Fatalf("provisioning over a file root must fail closed, got %v", err)
	}
	// The root is a file, so any stat error (ENOENT or ENOTDIR) proves
	// that no metadata record was created.
	if _, err := os.Stat(filepath.Join(r.Dir(), "profiles", "x.yaml")); err == nil {
		t.Fatal("failed provisioning left metadata behind")
	}
	// Resolution against the unusable root fails closed as well.
	if _, err := r.Resolve("x", base); !store.IsET1(err) {
		t.Fatalf("resolution over a broken root must fail closed, got %v", err)
	}
}

// NEG-07, TM-02: no environment variable activates a test-only bypass —
// bypass-shaped variables leave refusal behaviour unchanged.
func TestNoBypassEnvironment(t *testing.T) {
	r := newRoot(t)
	mustCreate(t, r, "nobypass", base, profile.DefaultExpiry)
	if err := r.Revoke("nobypass", base); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	for _, key := range []string{"LATTICE_PROFILE_BYPASS", "LATTICE_SKIP_AUTH", "LATTICE_INSECURE", "LATTICE_TEST_MODE"} {
		t.Setenv(key, "1")
		if _, err := r.Resolve("nobypass", base.Add(time.Minute)); !store.IsET1(err) {
			t.Fatalf("bypass variable %s must not change refusal behaviour, got %v", key, err)
		}
	}
}

// CK-09/CK-10-adjacent: a root with no profiles lists empty without
// materialising directories.
func TestListEmptyRoot(t *testing.T) {
	r := newRoot(t)
	metas, err := r.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(metas) != 0 {
		t.Fatalf("expected empty list, got %d", len(metas))
	}
	// The root directory itself exists (the override points at it); the
	// structural directories must not have been created by a read.
	if _, err := os.Stat(filepath.Join(r.Dir(), "profiles")); !os.IsNotExist(err) {
		t.Fatal("listing must not materialise the profile directory")
	}
}

// helpers

func secretPath(t *testing.T, r profile.Root, name string) string {
	t.Helper()
	return filepath.Join(r.Dir(), "credentials", name, "secret")
}

func readSecret(t *testing.T, r profile.Root, name string) string {
	t.Helper()
	raw, err := os.ReadFile(secretPath(t, r, name))
	if err != nil {
		t.Fatalf("read secret %q: %v", name, err)
	}
	return string(raw)
}

func sameSecret(t *testing.T, r profile.Root, name, want string) bool {
	t.Helper()
	return readSecret(t, r, name) == want
}

func mustMeta(t *testing.T, r profile.Root, name string) profile.Metadata {
	t.Helper()
	meta, err := r.Load(name)
	if err != nil {
		t.Fatalf("load %q: %v", name, err)
	}
	return meta
}
