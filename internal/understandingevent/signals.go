// Understanding Runtime stimulus projection for the Understanding Event
// (ECOS-F:15 WS-B-4, milestone M-B4-3; ADDENDUM-03/-04/-05/-06).
//
// The Stimulus Surface engine itself lives in internal/stimulus and is
// emitter-agnostic. This file is the Understanding Runtime's first-class
// emitter surface (IA-06.5): it projects the signal carriage of a loaded
// Understanding Event into stimulus.SignalEnvelope observations and nothing
// more. IA-06 casts a wider net — other emitters feed the same surface with
// their own sources — and nothing here claims Understanding ownership of the
// surface.
package understandingevent

import (
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/stimulus"

	"github.com/chorais/lattice/internal/store"
)

// SignalEnvelopes projects the signal carriage of a loaded Understanding
// Event into stimulus envelopes (ER-S2 lineage proof: Event → Signal →
// Replay). The projection is lossless (ADDENDUM-05 §7): each carriage record
// is preserved verbatim under Metadata["carriage"]; attribution, perspective
// and engram provenance derive from the Event record (DG-08 DP-ID-E,
// DG-06/DG-07). The source argument stamps every envelope as Historical or
// Replay observation (ADDENDUM-05 §10). Carriage records pass through
// uninterpreted (DP-UE-C): a record's "signal-type" key — when carried —
// becomes the routing type; no type is ever inferred.
func SignalEnvelopes(e gen.UnderstandingEvent, source string) ([]stimulus.SignalEnvelope, error) {
	if source != stimulus.SourceHistorical && source != stimulus.SourceReplay {
		return nil, store.ET1("signal-project", "", "Source", "signal projection source must be Historical or Replay (ADDENDUM-05 §10): "+source)
	}
	if e.Id == PlaceholderIdentity {
		return nil, store.ET1("signal-project", "", "Id", "the placeholder identity "+PlaceholderIdentity+" is retired (DP-UE-E/DP-UE-F); no stimulus envelope may carry it")
	}
	roles := attributionRoles(e.Attribution)
	if err := roles.Validate(); err != nil {
		return nil, err
	}
	perspectiveID := ""
	if e.DrivingPerspective != nil {
		perspectiveID = e.DrivingPerspective.Identifier
	}
	engramID := ""
	if e.OutputEngram != nil {
		engramID = e.OutputEngram.Identifier
	}
	envelopes := make([]stimulus.SignalEnvelope, 0, len(e.SignalCarriage))
	for i, record := range e.SignalCarriage {
		envelope := stimulus.SignalEnvelope{
			EventID:       e.Id,
			Source:        source,
			RequestedBy:   roles.RequestedBy,
			ExecutedBy:    roles.ExecutedBy,
			PerspectiveID: perspectiveID,
			EngramID:      engramID,
			Metadata:      map[string]any{"carriage": record, "carriage-position": i},
		}
		if v, ok := record["signal-id"].(string); ok {
			envelope.SignalID = v
		}
		if v, ok := record["signal-type"].(string); ok {
			envelope.SignalType = v
		}
		if v, ok := record["signal-category"].(string); ok {
			envelope.SignalCategory = v
		}
		if v, ok := record["magnitude"].(string); ok {
			envelope.Magnitude = v
		}
		if v, ok := record["timestamp"].(string); ok {
			if ts, err := time.Parse(time.RFC3339, v); err == nil {
				envelope.Timestamp = ts
			}
		}
		envelopes = append(envelopes, envelope)
	}
	return envelopes, nil
}
