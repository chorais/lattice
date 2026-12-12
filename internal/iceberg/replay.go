package iceberg

// replay.go — replay preservation realisation (IR-6, IPD-PD-7): the RP-1
// perpetual deterministic replay floor for Registry and Understanding
// material. Equivalence obligation of record: Equivalent Inputs → Equivalent
// Outputs, variance NONE (IRT-11/IRT-12/IRT-19).
//
// Verification is pure and deterministic: double execution over identical
// preserved inputs compared on canonical serialisations. No wall clock, no
// randomness. Divergence is a typed failure, never a silent success.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"

	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// resolveFingerprintProjection is the canonical projection of a ResolveResult
// for replay fingerprinting: every resolution-relevant field including the
// materialised document bytes, in a fixed field order.
type resolveFingerprintProjection struct {
	Identifier       string   `json:"identifier"`
	Verdict          string   `json:"verdict"`
	RegisterRevision int      `json:"register-revision"`
	Ref              string   `json:"ref"`
	State            string   `json:"state"`
	Current          string   `json:"current"`
	Superseded       bool     `json:"superseded"`
	RetiredBy        string   `json:"retired-by"`
	TombstoneFor     string   `json:"tombstone-for"`
	Candidates       []string `json:"candidates"`
	Lineage          []string `json:"lineage"`
	DerivedFrom      []string `json:"derived-from"`
	Document         []byte   `json:"document"`
}

// RegistryReplayFingerprint renders the replay identity of one resolution:
// a stable digest over the canonical projection. Equivalent inputs → equal
// fingerprints.
func RegistryReplayFingerprint(res registry.ResolveResult) (string, error) {
	p := resolveFingerprintProjection{
		Identifier:       res.Identifier,
		Verdict:          string(res.Verdict),
		RegisterRevision: res.RegisterRevision,
		Ref:              res.Ref.String(),
		State:            string(res.State),
		Current:          res.Current.String(),
		Superseded:       res.Superseded,
		RetiredBy:        res.RetiredBy.String(),
		TombstoneFor:     res.TombstoneFor.String(),
		Candidates:       refsToStrings(res.Candidates),
		Lineage:          refsToStrings(res.Lineage),
		DerivedFrom:      refsToStrings(res.DerivedFrom),
		Document:         res.Document,
	}
	data, err := json.Marshal(p)
	if err != nil {
		return "", store.ET1(opIceberg, "IPD-D7", "fingerprint",
			"replay fingerprint serialisation failed: "+err.Error())
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// VerifyRegistryReplay verifies RP-1 registry replay equivalence: the
// identifier is resolved twice and both resolutions must carry an identical
// fingerprint. Variance NONE or typed failure.
func VerifyRegistryReplay(reg *registry.Registry, identifier string) (string, error) {
	if reg == nil {
		return "", store.ET1(opIceberg, "IPD-D7", "registry",
			"replay verification requires a registry surface (fail closed)")
	}
	first, err := reg.Resolve(identifier)
	if err != nil {
		return "", err
	}
	second, err := reg.Resolve(identifier)
	if err != nil {
		return "", err
	}
	fp1, err := RegistryReplayFingerprint(first)
	if err != nil {
		return "", err
	}
	fp2, err := RegistryReplayFingerprint(second)
	if err != nil {
		return "", err
	}
	if fp1 != fp2 {
		return "", store.ET1(opIceberg, "IPD-D7", "replay",
			"registry replay variance detected for "+identifier+": equivalent inputs must produce equivalent resolution with variance NONE (IPD-D7 RP-1)")
	}
	return fp1, nil
}

// VerifyUnderstandingReplay verifies RP-1 understanding replay equivalence:
// the completed event is loaded from the provider and reconstructed twice;
// both reconstructions must be deeply identical. Variance NONE or typed
// failure. Corruption during load surfaces as the typed ET-1 of the record
// layer (mapped to UNRECOVERABLE at rehydration — RAT-B2-F-1).
func VerifyUnderstandingReplay(st store.Store, eventID string) error {
	if st == nil {
		return store.ET1(opIceberg, "IPD-D7", "provider",
			"understanding replay verification requires a store provider (fail closed)")
	}
	firstInputs, err := understandingevent.ReplayLoad(st, eventID)
	if err != nil {
		return err
	}
	first, err := understandingevent.Reconstruct(firstInputs)
	if err != nil {
		return err
	}
	secondInputs, err := understandingevent.ReplayLoad(st, eventID)
	if err != nil {
		return err
	}
	second, err := understandingevent.Reconstruct(secondInputs)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(first, second) {
		return store.ET1(opIceberg, "IPD-D7", "replay",
			"understanding replay variance detected for "+eventID+": equivalent inputs must produce equivalent reconstruction with variance NONE (IPD-D7 RP-1)")
	}
	return nil
}

// UnderstandingReplayMaterial recovers the full replay anchor projection and
// its reconstruction for disclosure (RH-3 evidence material).
func UnderstandingReplayMaterial(st store.Store, eventID string) (understandingevent.ReplayContext, error) {
	inputs, err := understandingevent.ReplayLoad(st, eventID)
	if err != nil {
		return understandingevent.ReplayContext{}, err
	}
	return understandingevent.Reconstruct(inputs)
}
