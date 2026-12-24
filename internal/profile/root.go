// Package profile realises the CLI/CI-1 local profile architecture
// (AUTHORITY-ECOS-F-18-CLI-CI-SECURITY-FOUNDATION-IMPLEMENTATION-01 §2.1):
// ~/.lattice as the standard user-local Lattice configuration root, named
// profiles with metadata separated from secret material, credential
// material in restrictive local storage, and deterministic fail-closed
// resolution over the F18-1 identity foundation.
//
// Binding security posture of this package:
//
//   - A profile selects an identity context; it never grants authority
//     (WS-B-3). Profile resolution yields the authority-free identity
//     AuthContext of F18-1 and nothing else.
//   - Profiles and their credential material live outside any repository.
//     An override of the profile root is refused when it would place
//     profile storage at or inside the working directory, or when the
//     working directory sits inside the profile tree — a profile root can
//     never silently become repository- or fixture-controlled storage
//     (PROF-02, PROF-11, NEG-09, TM-01/TM-09/TM-14).
//   - Missing, malformed, expired, revoked or suspended profiles fail
//     closed through the real F18-1 Authenticate path; there is no
//     fallback to another profile and no anonymous or test-only bypass
//     (PROF-04, PROF-05, NEG-01..NEG-07, NEG-12).
//   - Secret material never appears in metadata, diagnostics or audit
//     records (PROF-08, CI-T07, TM-07).
package profile

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// EnvHome is the profile-home override environment variable. CI jobs and
// tests set it to an isolated temporary directory; it must never point at
// repository-internal or working-directory-internal storage (PROF-11).
const EnvHome = "LATTICE_HOME"

// profileRootName is the fixed directory name of the profile root under
// the user's home directory. The default root is outside any repository
// by construction.
const profileRootName = ".lattice"

// Root is a validated profile root directory. Construction is the only
// place boundary rules are enforced; every operation reads paths only
// under the validated root.
type Root struct {
	dir string
}

// Dir returns the validated profile root path.
func (r Root) Dir() string { return r.dir }

// DefaultRootPath returns the standard profile root under the given home
// directory: <home>/.lattice.
func DefaultRootPath(home string) string {
	return filepath.Join(home, profileRootName)
}

// ResolveRoot resolves the profile root. When the LATTICE_HOME override is
// set it is used verbatim; otherwise the default <home>/.lattice root is
// used. The root is not created here — creation happens in the operations
// that need it, so a read-only listing against an absent root yields an
// empty result rather than a materialised directory.
//
// Boundary rules (fail closed, typed ET-1 refusals):
//
//   - the effective root must be absolute (a relative override is refused
//     rather than silently resolved, because relative paths are the
//     traversal vector);
//   - the working directory must not sit inside the profile root and the
//     root must not equal the working directory;
//   - an override must additionally not sit inside the working directory
//     (profile storage can never land in the repository or any other
//     working tree). The default root is exempt from this single rule
//     because <home>/.lattice legitimately sits inside <home>.
//
// All comparisons run against symlink-resolved real paths so that
// /var/... versus /private/var/... style aliases cannot smuggle a root
// past the boundary.
func ResolveRoot(cwd string) (Root, error) {
	raw := strings.TrimSpace(os.Getenv(EnvHome))
	overridden := raw != ""
	if !overridden {
		home, err := os.UserHomeDir()
		if err != nil || strings.TrimSpace(home) == "" {
			return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root",
				"the profile root cannot be resolved: no "+EnvHome+" override and no usable home directory")
		}
		raw = DefaultRootPath(home)
	} else if !filepath.IsAbs(raw) {
		return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root",
			"the "+EnvHome+" profile-home override must be an absolute path; relative overrides are refused (PROF-11, NEG-09)")
	}
	return validateRoot(raw, cwd, overridden)
}

// validateRoot applies the boundary rules to a candidate root path.
// overridden records whether the candidate came from the LATTICE_HOME
// override rather than the fixed default root.
func validateRoot(raw, cwd string, overridden bool) (Root, error) {
	if strings.TrimSpace(raw) == "" {
		return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root", "the profile root must be non-empty")
	}
	root := resolveReal(raw)
	if !filepath.IsAbs(root) {
		return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root",
			"the profile root must be an absolute path")
	}
	if strings.TrimSpace(cwd) != "" {
		work := resolveReal(cwd)
		if !filepath.IsAbs(work) {
			return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root",
				"the working directory must be an absolute path")
		}
		if work == root {
			return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root",
				"the profile root must not be the working directory (PROF-11, CK-17)")
		}
		if isWithin(work, root) {
			return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root",
				"the working directory must not sit inside the profile root: profile storage and working trees must stay separate (PROF-11, CK-17)")
		}
		if overridden && isWithin(root, work) {
			return Root{}, store.ET1("profile-root", ruleProfileConfig, "Root",
				"the "+EnvHome+" override must not sit inside the working directory: profile credential material can never be placed in repository or working-tree storage (PROF-02, PROF-11, TM-01/TM-14)")
		}
	}
	return Root{dir: root}, nil
}

// resolveReal resolves symlinks along an existing prefix of the path so
// that containment comparisons compare real locations. A path that does
// not exist yet is anchored at its nearest existing ancestor.
func resolveReal(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	probe := abs
	for {
		resolved, err := filepath.EvalSymlinks(probe)
		if err == nil {
			if probe == abs {
				return resolved
			}
			rest, err := filepath.Rel(probe, abs)
			if err != nil {
				return resolved
			}
			return filepath.Join(resolved, rest)
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			return abs
		}
		probe = parent
	}
}

// isWithin reports whether candidate lies inside (or equals) dir. It
// mirrors the containment rule of the identity store boundary.
func isWithin(candidate, dir string) bool {
	if candidate == dir {
		return true
	}
	rel, err := filepath.Rel(dir, candidate)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
