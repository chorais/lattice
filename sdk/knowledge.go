// Knowledge-plane SDK surface (approved OUTCOME-B capabilities: Knowledge
// Query, Knowledge Inspection): deterministic query dispatch, object
// status, record verification, enumeration, address resolution, lookup,
// inspection, explanation and address-determinism verification.
//
// Everything here is a faithful facade over the certified addressing and
// operator surfaces — the same parse, the same resolution engine, the same
// honest degradation posture. The SDK never synthesises presence, never
// widens visibility and never repairs a refused address (ET-1/ET-2
// discipline carries through unchanged).
package sdk

import (
	"fmt"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/store"
)

// Identity is the SDK mirror of the addressing identity.
type Identity struct {
	Namespace string
	Name      string
	Version   string
}

// AddressKind values of record (SDK mirror of the addressing kinds).
const (
	AddressKindObject       = "OBJECT"
	AddressKindRegistryMode = "REGISTRY-MODE"
	AddressKindLocator      = "LOCATOR"
)

// ResolutionKind values of record (SDK mirror of the resolution kinds).
const (
	ResolutionKindObject        = "OBJECT"
	ResolutionKindRegistryMode  = "REGISTRY-MODE"
	ResolutionKindLocatorDomain = "LOCATOR-DOMAIN"
	ResolutionKindLocatorNode   = "LOCATOR-NODE"
	ResolutionKindLocatorBndry  = "LOCATOR-BOUNDARY"
	ResolutionKindLocatorScope  = "LOCATOR-SCOPE"
	ResolutionKindLocatorRoute  = "LOCATOR-ROUTE"
	ResolutionKindLocatorClass  = "LOCATOR-CLASS"
)

// FailureKind values of record (SDK mirror of the addressing failure
// kinds). VISIBILITY-DENIED is the definitive honest negative; every other
// kind is a refusal.
const (
	FailureKindInvalidAddress     = "INVALID-ADDRESS"
	FailureKindAuthorityBoundary  = "AUTHORITY-BOUNDARY"
	FailureKindNoAuthority        = "NO-AUTHORITY"
	FailureKindUnresolved         = "UNRESOLVED"
	FailureKindVisibilityDenied   = "VISIBILITY-DENIED"
	FailureKindEstateInconsistent = "ESTATE-INCONSISTENCY"
)

// AddressFailure is the SDK mirror of an addressing failure.
type AddressFailure struct {
	Kind   string
	Rule   string
	Detail string
}

// Address is the SDK mirror of a parsed address.
type Address struct {
	Raw         string
	Kind        string
	Scheme      string
	Designation string
	Identity    Identity
	Class       string
	Locator     string
	LocatorRest string
	Plane       string
}

// Resolution is the SDK mirror of a certified resolution outcome. The
// certified procedure trace is carried verbatim; Failure is populated when
// the resolution failed (VISIBILITY-DENIED is an honest outcome, not an
// error).
type Resolution struct {
	Address     string
	Normalised  bool // the declared address was colon-normalised before parsing
	Kind        string
	Scheme      string
	Class       string
	Identity    Identity
	Ref         RecordRef
	State       string
	Found       bool
	Visible     bool
	Document    []byte
	LocatorNote string
	Trace       []string
	Failure     *AddressFailure
}

// ObjectStatus is the SDK mirror of the operator status outcome for one
// register identity. Absence is Found=false, never an error at the Status
// surface (honest degradation is the caller's classification choice; the
// object-query surface converts absence into an ET-2-classified error).
type ObjectStatus struct {
	Address  string
	Class    string
	ID       string
	Found    bool
	State    string
	Ref      RecordRef
	Document []byte
	Trace    []string
}

// LookupResult is one address lookup hit.
type LookupResult struct {
	Address string
	Ref     RecordRef
	Family  string
	State   string
}

// AddressVerification is the outcome of the resolve-twice determinism
// check: the same address resolved twice must render identically.
type AddressVerification struct {
	Address         string
	ParseValid      bool
	Deterministic   bool
	FirstRendering  string
	SecondRendering string
}

// InspectResult is the outcome of inspecting one declared address. For
// non-object addresses the outcome is classification-only (the resolution
// plane owns locator semantics; no object is named).
type InspectResult struct {
	Address        string
	Normalised     bool
	Classification string // OBJECT | REGISTRY-MODE | LOCATOR
	LocatorKind    string
	Resolved       bool // an object resolution was performed
	Resolution     *Resolution
	// HonestNegative records a visibility-denied outcome: located, but not
	// deliverable at access. This is a definitive outcome, never a refusal.
	HonestNegative bool
}

// Explanation is the always-succeeding explanation outcome for one declared
// address: the resolution steps, the terminal outcome and the legend.
// Parse failures surface as resolution failures here, never as SDK errors —
// explaining a malformed address explains the refusal.
type Explanation struct {
	Address    string
	Normalised bool
	Steps      []string
	Terminal   string
	Legend     []string
}

// timestampUTC renders the CLI discovery timestamp format.
func timestampUTC() string {
	return time.Now().UTC().Format("20060102T150405.000000000")
}

// normaliseAddress mirrors the CLI address normalisation: a scheme:id
// address is normalised to scheme://id and the normalisation is disclosed
// (never silent). Returns the canonical form and whether normalisation
// occurred.
func normaliseAddress(raw string) (string, bool) {
	if !strings.Contains(raw, "://") && strings.Contains(raw, ":") {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			return parts[0] + "://" + parts[1], true
		}
	}
	return raw, false
}

// mirrorIdentity converts an internal identity into the SDK mirror.
func mirrorIdentity(i addressing.Identity) Identity {
	return Identity{Namespace: i.Namespace, Name: i.Name, Version: i.Version}
}

// mirrorRef converts an internal record reference into the SDK mirror.
func mirrorRef(r store.RecordRef) RecordRef {
	return RecordRef{Class: r.Class, ID: r.ID}
}

// mirrorAddress converts a parsed internal address into the SDK mirror.
func mirrorAddress(a addressing.Address) Address {
	return Address{
		Raw:         a.Raw,
		Kind:        string(a.Kind),
		Scheme:      a.Scheme,
		Designation: a.Designation,
		Identity:    mirrorIdentity(a.Identity),
		Class:       a.Class,
		Locator:     string(a.Locator),
		LocatorRest: a.LocatorRest,
		Plane:       a.Plane,
	}
}

// mirrorFailure converts an internal addressing failure into the SDK mirror.
func mirrorFailure(f *addressing.Failure) *AddressFailure {
	if f == nil {
		return nil
	}
	return &AddressFailure{Kind: string(f.Kind), Rule: f.Rule, Detail: f.Detail}
}

// mirrorResolution converts an internal resolution into the SDK mirror.
func mirrorResolution(res addressing.Resolution) Resolution {
	out := Resolution{
		Address:     res.Address,
		Kind:        string(res.Kind),
		Scheme:      res.Scheme,
		Class:       res.Class,
		Identity:    mirrorIdentity(res.Identity),
		Ref:         mirrorRef(res.Ref),
		State:       string(res.State),
		Found:       res.Found,
		Visible:     res.Visible,
		Document:    res.Document,
		LocatorNote: res.LocatorNote,
		Trace:       append([]string(nil), res.Trace...),
		Failure:     mirrorFailure(res.Failure),
	}
	return out
}

// parseSDKAddress parses a declared address with CLI normalisation parity.
func parseSDKAddress(raw string) (addr addressing.Address, normalised bool, fail *addressing.Failure) {
	canonical, normalised := normaliseAddress(raw)
	addr, fail = addressing.ParseAddress(canonical)
	return addr, normalised, fail
}

// resolveMirrored resolves one declared address and mirrors the outcome.
// Refusal failures (anything other than VISIBILITY-DENIED) surface as
// errors; a visibility denial is returned as a populated honest outcome
// with a nil error.
func (s *Session) resolveMirrored(raw string) (Resolution, error) {
	canonical, normalised := normaliseAddress(raw)
	res := s.sess.Resolver.Resolve(canonical)
	out := mirrorResolution(res)
	out.Normalised = normalised
	if res.Failure != nil && res.Failure.Kind != addressing.FailureVisibilityDenied {
		return out, fmt.Errorf("sdk: resolve %q: %s: %s", raw, res.Failure.Kind, res.Failure.Detail)
	}
	return out, nil
}

// renderingOf mirrors the CLI determinism rendering of a resolution:
// kind/class/found/visible/state, the record reference when present, the
// failure kind when present, then the certified trace.
func renderingOf(res addressing.Resolution) string {
	out := fmt.Sprintf("kind=%s class=%s found=%t visible=%t state=%s",
		res.Kind, res.Class, res.Found, res.Visible, res.State)
	if res.Ref.Class != "" || res.Ref.ID != "" {
		out += " ref=" + res.Ref.String()
	}
	if res.Failure != nil {
		out += " failure=" + string(res.Failure.Kind)
	}
	out += "\n" + strings.Join(res.Trace, "\n")
	return out
}

// ObjectQuery resolves one declared address and discloses its object
// status — the SDK mirror of the CLI object-query form (AC-CLI-14, E2E-4).
// Absence is an honest ET-2-classified error ("the estate never synthesises
// presence"), never a success-shaped empty result.
func (s *Session) ObjectQuery(address string, wantTrace bool) (ObjectStatus, error) {
	class, id, err := addressTarget(address)
	if err != nil {
		return ObjectStatus{}, err
	}
	st, err := s.sess.Status(class, id)
	if err != nil {
		return ObjectStatus{}, fmt.Errorf("sdk: object query %s: %w", address, err)
	}
	if !st.Found {
		// ET-2 honest degradation, classified as an error so callers can
		// test IsET2(err) — the wording mirrors the CLI disclosure.
		return ObjectStatus{}, fmt.Errorf("sdk: object query: %w", store.ET2("sdk-object-query", fmt.Sprintf("%s not found (ET-2 honest degradation; the estate never synthesises presence)", st.Address)))
	}
	out := ObjectStatus{
		Address:  st.Address,
		Class:    st.Class,
		ID:       st.ID,
		Found:    st.Found,
		State:    st.State,
		Ref:      mirrorRef(st.Ref),
		Document: st.Document,
		Trace:    append([]string(nil), st.Trace...),
	}
	if !wantTrace {
		out.Trace = nil
	}
	return out, nil
}

// Status resolves one register identity through the certified resolution
// engine. Absence is Found=false with a nil error — the honest degradation
// posture of the status surface (use ObjectQuery or VerifyRecord when an
// error-classified absence is required).
func (s *Session) Status(class, id string) (ObjectStatus, error) {
	st, err := s.sess.Status(class, id)
	if err != nil {
		return ObjectStatus{}, fmt.Errorf("sdk: status %s/%s: %w", class, id, err)
	}
	return ObjectStatus{
		Address:  st.Address,
		Class:    st.Class,
		ID:       st.ID,
		Found:    st.Found,
		State:    st.State,
		Ref:      mirrorRef(st.Ref),
		Document: st.Document,
		Trace:    append([]string(nil), st.Trace...),
	}, nil
}

// VerifyRecord verifies one identity: the record must exist, the stored
// document must revalidate on retrieval and the chain state is disclosed.
// A retired chain verifies with its RETIRED state disclosed — retirement is
// a state, not a defect. Absence is an error (ET-2 honest degradation):
// the absence posture is classified at the facade boundary through the
// status surface, so callers can test IsET2(err) without depending on the
// operator's error wording.
func (s *Session) VerifyRecord(class, id string) (ObjectStatus, error) {
	pre, err := s.sess.Status(class, id)
	if err != nil {
		return ObjectStatus{}, fmt.Errorf("sdk: verify %s/%s: %w", class, id, err)
	}
	if !pre.Found {
		return ObjectStatus{}, fmt.Errorf("sdk: verify: %w", store.ET2("sdk-verify", fmt.Sprintf("%s not found (ET-2 honest degradation; the estate never synthesises presence)", pre.Address)))
	}
	st, err := s.sess.Verify(class, id)
	if err != nil {
		return ObjectStatus{}, fmt.Errorf("sdk: verify %s/%s: %w", class, id, err)
	}
	return ObjectStatus{
		Address:  st.Address,
		Class:    st.Class,
		ID:       st.ID,
		Found:    st.Found,
		State:    st.State,
		Ref:      mirrorRef(st.Ref),
		Document: st.Document,
		Trace:    append([]string(nil), st.Trace...),
	}, nil
}

// Enumerate lists the stored record references of one class through the
// runtime store — the SDK mirror of the CLI enumerate posture.
func (s *Session) Enumerate(class string) ([]RecordRef, error) {
	refs, err := s.rt.Store().Enumerate(class)
	if err != nil {
		return nil, fmt.Errorf("sdk: enumerate %s: %w", class, err)
	}
	out := make([]RecordRef, 0, len(refs))
	for _, r := range refs {
		out = append(out, mirrorRef(r))
	}
	return out, nil
}

// Lookup addresses the address plane directly: declared records are listed
// through the certified resolver and filtered by class, scheme and a
// substring pattern (CLI lookup parity — the filter is client-side
// disclosure, never an estate read widening).
func (s *Session) Lookup(classFilter, schemeFilter, pattern string) ([]LookupResult, error) {
	addrs, err := s.sess.Resolver.LookupAddresses(classFilter, schemeFilter)
	if err != nil {
		return nil, fmt.Errorf("sdk: lookup: %w", err)
	}
	out := make([]LookupResult, 0, len(addrs))
	for _, a := range addrs {
		if pattern != "" &&
			!strings.Contains(a.Address, pattern) &&
			!strings.Contains(a.Ref.Class, pattern) &&
			!strings.Contains(a.Ref.ID, pattern) {
			continue
		}
		out = append(out, LookupResult{
			Address: a.Address,
			Ref:     mirrorRef(a.Ref),
			Family:  a.Family,
			State:   string(a.State),
		})
	}
	return out, nil
}

// Resolve resolves one declared address through the certified engine.
// Colon-form addresses are normalised with disclosure (Normalised=true).
// Refusal failures are SDK errors; a VISIBILITY-DENIED outcome is returned
// with a nil error and a populated Failure — the definitive honest negative.
func (s *Session) Resolve(address string) (Resolution, error) {
	return s.resolveMirrored(address)
}

// Trace resolves one declared address and returns the outcome with its
// certified procedure trace regardless of failure kind — the raw trace
// surface. Parse failures are SDK errors (an unparseable address has no
// certified procedure to trace).
func (s *Session) Trace(address string) (Resolution, error) {
	canonical, normalised := normaliseAddress(address)
	_, fail := addressing.ParseAddress(canonical)
	if fail != nil {
		return Resolution{}, fmt.Errorf("sdk: trace %q: %s: %s", address, fail.Kind, fail.Detail)
	}
	res := s.sess.Resolver.Resolve(canonical)
	out := mirrorResolution(res)
	out.Normalised = normalised
	return out, nil
}

// VerifyAddress resolves one declared address twice and compares the
// renderings: resolution is deterministic or the estate is inconsistent.
// Parse failures surface as an error.
func (s *Session) VerifyAddress(address string) (AddressVerification, error) {
	canonical, _ := normaliseAddress(address)
	_, fail := addressing.ParseAddress(canonical)
	if fail != nil {
		return AddressVerification{}, fmt.Errorf("sdk: verify address %q: %s: %s", address, fail.Kind, fail.Detail)
	}
	first := renderingOf(s.sess.Resolver.Resolve(canonical))
	second := renderingOf(s.sess.Resolver.Resolve(canonical))
	return AddressVerification{
		Address:         address,
		ParseValid:      true,
		Deterministic:   first == second,
		FirstRendering:  first,
		SecondRendering: second,
	}, nil
}

// Inspect inspects one declared address: non-object addresses are
// classified only (the resolution plane owns locator semantics); object
// addresses are resolved and summarised. A visibility denial is an honest
// outcome (HonestNegative=true, nil error); any other resolution failure is
// an SDK error.
func (s *Session) Inspect(address string) (InspectResult, error) {
	canonical, normalised := normaliseAddress(address)
	addr, fail := addressing.ParseAddress(canonical)
	if fail != nil {
		return InspectResult{}, fmt.Errorf("sdk: inspect %q: %s: %s", address, fail.Kind, fail.Detail)
	}
	out := InspectResult{
		Address:        address,
		Normalised:     normalised,
		Classification: string(addr.Kind),
		LocatorKind:    string(addr.Locator),
	}
	if addr.Kind != addressing.KindObject {
		return out, nil
	}
	res := s.sess.Resolver.Resolve(canonical)
	mirrored := mirrorResolution(res)
	mirrored.Normalised = normalised
	out.Resolved = true
	out.Resolution = &mirrored
	if res.Failure != nil {
		if res.Failure.Kind == addressing.FailureVisibilityDenied {
			out.HonestNegative = true
			return out, nil
		}
		return out, fmt.Errorf("sdk: inspect %q: %s: %s", address, res.Failure.Kind, res.Failure.Detail)
	}
	// Retirement is the other honest-negative posture: the identity is
	// located (Found) but its content is withheld per registry query
	// discipline (Visible=false, nil failure) — a definitive outcome, never
	// a synthesised success or an error.
	if res.Found && !res.Visible {
		out.HonestNegative = true
		return out, nil
	}
	return out, nil
}

// Explain explains one declared address: the numbered resolution steps, the
// terminal outcome and the legend. Explaining always succeeds — a malformed
// address is explained as an INVALID-ADDRESS resolution failure, never an
// SDK error (CLI explain parity).
func (s *Session) Explain(address string) (Explanation, error) {
	canonical, normalised := normaliseAddress(address)
	res := s.sess.Resolver.Resolve(canonical)
	out := Explanation{Address: address, Normalised: normalised}
	for _, step := range res.Trace {
		out.Steps = append(out.Steps, step)
	}
	if res.Failure != nil {
		out.Terminal = fmt.Sprintf("REFUSED: %s — %s", res.Failure.Kind, res.Failure.Detail)
	} else if !res.Found {
		out.Terminal = "NOT FOUND: the estate never synthesises presence"
	} else if !res.Visible {
		out.Terminal = "LOCATED BUT WITHHELD: the visibility gate denies delivery at access"
	} else {
		out.Terminal = "RESOLVED: located, visible and deliverable"
	}
	out.Legend = []string{
		"OBJECT — a register identity of the knowledge plane",
		"REGISTRY-MODE — a registry-plane declaration",
		"LOCATOR — an organisational or routing locator",
		"VISIBILITY-DENIED — located but not deliverable at access (honest outcome)",
	}
	return out, nil
}

// addressTarget mirrors the CLI lifecycle address target: normalise, parse,
// require an object address, resolve the register class from the scheme
// (falling back to the address class), and refuse anything the lifecycle
// surface cannot name.
func addressTarget(raw string) (class, id string, err error) {
	canonical, _ := normaliseAddress(raw)
	addr, fail := addressing.ParseAddress(canonical)
	if fail != nil {
		return "", "", fmt.Errorf("sdk: address %q refused: %s", raw, fail.Detail)
	}
	if addr.Kind != addressing.KindObject {
		return "", "", fmt.Errorf("sdk: address %q is not an object address", raw)
	}
	if c, ok := operator.SchemeForClass(addr.Scheme); ok {
		return c, addr.Identity.Name, nil
	}
	if addr.Class != "" {
		return addr.Class, addr.Identity.Name, nil
	}
	return "", "", fmt.Errorf("sdk: address %q scheme %q is not lifecycle-realised (declared: assertion, perspective, lens, engram)", raw, addr.Scheme)
}
