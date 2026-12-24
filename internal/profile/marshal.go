package profile

import (
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// marshalMetadata serialises the non-secret metadata record. Metadata is
// intentionally small and closed: no field accepts secret material, so no
// marshal path can smuggle credential material into configuration
// (CK-11, TM-07/TM-14).
func marshalMetadata(meta Metadata) ([]byte, error) {
	raw, err := yaml.Marshal(meta)
	if err != nil {
		return nil, store.ET1("profile-metadata", ruleProfileConfig, "Name",
			"the profile metadata could not be serialised: "+err.Error())
	}
	return raw, nil
}
