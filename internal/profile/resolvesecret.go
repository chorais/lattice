package profile

// ResolveSecret returns the credential secret material of a profile
// without performing authentication (F18-3 CLI/CI-2: the service-call
// command presents the profile credential to the service boundary, and
// the boundary performs the F18-1 authentication itself — the client must
// not pre-authenticate on a separate code path). It composes the same
// closed checks as resolution: the metadata must exist and be complete,
// and the secret file must pass the identical presence, permission and
// format checks — there is no weaker read path (CK-11/CK-12 posture
// preserved; PROF-05, CI-SEC-05).
//
// Additive F18-3 surface: no existing profile behaviour is modified.
func (r Root) ResolveSecret(name string) (Metadata, string, error) {
	meta, err := r.Load(name)
	if err != nil {
		return Metadata{}, "", err
	}
	secret, err := readSecretFile(r.secretPath(name))
	if err != nil {
		return Metadata{}, "", err
	}
	return meta, secret, nil
}
