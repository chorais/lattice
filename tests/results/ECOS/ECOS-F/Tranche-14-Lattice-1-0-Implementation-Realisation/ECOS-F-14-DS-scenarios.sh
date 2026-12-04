#!/bin/sh
# ECOS-F-14-DS canonical scenario corpus — Mode B (CLI scripting) driver.
# Commission: AUTHORITY-ECOS-F-14-D-SCENARIOS-COMMISSION-01.
# Each scenario executes against its own fresh estate; every command is
# logged with its exit status. Gaps are demonstrated, never masked.
set -u

HERE=$(cd "$(dirname "$0")" && pwd)
LOG="$HERE/ECOS-F-14-DS-scenarios.log"
L=/tmp/ws14ds/lattice
REPO=/Users/calum.shaw-mackay/dev/lattice
E=/tmp/ws14ds/ls0
CFG="$E/.lattice/config.yaml"

rm -rf /tmp/ws14ds/ls1 /tmp/ws14ds/ls2 /tmp/ws14ds/ls3 /tmp/ws14ds/ls4 \
       /tmp/ws14ds/ls5 /tmp/ws14ds/ls6 /tmp/ws14ds/ls7 \
       /tmp/ws14ds/understanding-ls6 /tmp/ws14ds/understanding-ls6-evidence

hdr() {
  printf '\n===================================================================\n' >> "$LOG"
  printf '%s\n' "$1" >> "$LOG"
  printf 'estate: filesystem %s  |  register revision 14\n' "$E" >> "$LOG"
  printf '===================================================================\n' >> "$LOG"
}

note() {
  printf '%s\n' "--- NOTE: $1 ---" >> "$LOG"
}

newestate() {
  E="/tmp/ws14ds/$1"
  CFG="$E/.lattice/config.yaml"
  mkdir -p "$E/.lattice"
  printf 'provider: filesystem\nlocation: %s\n' "$E" > "$CFG"
}

run() {
  printf '$ %s\n' "$1" >> "$LOG"
  eval "$1" >> "$LOG" 2>&1
  printf '[exit %d]\n' "$?" >> "$LOG"
}

: > "$LOG"

newestate ls1
hdr "LS-1  Delayed Project  (competing assertions, perspectives, risk lens, SP-7 disclosure)"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls1-eng-cause\", \"Statement\": \"The delivery delay was caused by an under-specified integration contract between the registry and addressing subsystems.\", \"Fact Status\": \"Supposed\", \"Canonical Confidence\": \"0.72\", \"Perspective Confidence Profiles\": {\"engineering\": \"0.85\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls1-eng-cause-evidence-000\"}], \"Provenance\": \"Inferred\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls1-sales-cause\"}], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls1-sales-cause\", \"Statement\": \"The delivery delay was caused by scope expansion agreed with the customer, not by technical fault.\", \"Fact Status\": \"Supposed\", \"Canonical Confidence\": \"0.66\", \"Perspective Confidence Profiles\": {\"sales\": \"0.88\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls1-sales-cause-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls1-eng-cause\"}], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L lookup ls1- -provider filesystem -location $E"
run "$L discover -id ls1-discovery-baseline -provider filesystem -location $E"
run "$L perspective create ls1-persp-engineering -purpose \"Engineering view: correlate the technical cause assertion with schedule risk.\" -confidence 0.85 -config $CFG"
run "$L perspective create ls1-persp-sales -purpose \"Sales view: track the commercial cause assertion and customer commitments.\" -confidence 0.82 -config $CFG"
run "$L perspective show ls1-persp-engineering -config $CFG"
run "$L lens create ls1-lens-risk -purpose \"Risk lens: surface schedule-threatening understanding first.\" -confidence 0.75 -config $CFG"
note "SP-7 disclosure: the ordering digest below is expected to equal the baseline digest — discovery is perspective-invariant at Register Revision 14."
run "$L discover -id ls1-discovery-with-perspectives -provider filesystem -location $E"
note "Expected honest denial: FA-PERSPECTIVE is outside the ratified discovery scope set (content-free ECOS-F:6 denial) and B-7-denied."
run "$L discover -class FA-PERSPECTIVE -provider filesystem -location $E"
run "$L engram create ls1-engram-delay -perspective ls1-persp-engineering -knowledge ls1-eng-cause -confidence 0.74 -config $CFG"
run "$L engram show ls1-engram-delay -config $CFG"
run "$L verify engram://ls1-engram-delay -config $CFG"
run "$L trace engram://ls1-engram-delay -config $CFG"
run "$L query assertion://ls1-eng-cause -config $CFG"
run "$L query assertion://ls1-sales-cause -config $CFG"
run "$L explain assertion://ls1-eng-cause -config $CFG"

newestate ls2
hdr "LS-2  Corporate Reorganisation  (assertion versioning, retirement, historical retrieval, SP-5 disclosure)"
run "$L assertion create ls2-org-design -statement \"Organisation design: centralised reporting lines with a single integration office.\" -confidence 0.80 -config $CFG"
run "$L discover -id ls2-discovery-pre-evolution -provider filesystem -location $E"
run "$L assertion update ls2-org-design -statement \"Organisation design: federated reporting lines; the integration office is dissolved into domain teams.\" -config $CFG"
run "$L assertion show ls2-org-design -config $CFG"
run "$L trace assertion://ls2-org-design -config $CFG"
run "$L registry query -provider filesystem -location $E -class FA-ASSERTION -id ls2-org-design"
run "$L assertion create ls2-policy-escalation -statement \"Escalation policy: all cross-team decisions route through the integration office.\" -config $CFG"
run "$L lookup ls2- -provider filesystem -location $E"
run "$L assertion retire ls2-policy-escalation -config $CFG"
run "$L registry enumerate -provider filesystem -location $E -class FA-ASSERTION"
note "SP-5 disclosure: retired chains are located by resolution, not listed; retired content is withheld through the CLI."
run "$L lookup ls2- -provider filesystem -location $E"
run "$L assertion show ls2-policy-escalation -config $CFG"
note "Expected honest fail-closed outcome: the retired chain is still enumerated into the candidate set, designated, and then resolution withholds content, so the DM-1 chain refuses as an estate inconsistency. Post-retirement discovery is not operable at Register Revision 14."
run "$L discover -id ls2-discovery-post-retirement -provider filesystem -location $E"
run "$L explain assertion://ls2-org-design -config $CFG"

newestate ls3
hdr "LS-3  Product Strategy Conflict  (dissonance across product, engineering and security; truth is not overwritten)"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls3-product-goal\", \"Statement\": \"The platform should expose every capability directly through the CLI to maximise adoption.\", \"Fact Status\": \"Supposed\", \"Canonical Confidence\": \"0.75\", \"Perspective Confidence Profiles\": {\"product\": \"0.85\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls3-product-goal-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls3-sec-goal\"}], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls3-eng-goal\", \"Statement\": \"The platform should minimise CLI surface until the underlying machinery is certified, to reduce maintenance load.\", \"Fact Status\": \"Supposed\", \"Canonical Confidence\": \"0.70\", \"Perspective Confidence Profiles\": {\"engineering\": \"0.80\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls3-eng-goal-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls3-product-goal\"}], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls3-sec-goal\", \"Statement\": \"The platform should withhold capability content until visibility governance is complete.\", \"Fact Status\": \"Supposed\", \"Canonical Confidence\": \"0.68\", \"Perspective Confidence Profiles\": {\"security\": \"0.83\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls3-sec-goal-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls3-product-goal\"}], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L discover -id ls3-discovery-baseline -provider filesystem -location $E"
run "$L perspective create ls3-persp-product -purpose \"Product view over strategy assertions.\" -confidence 0.80 -config $CFG"
run "$L perspective create ls3-persp-engineering -purpose \"Engineering view over strategy assertions.\" -confidence 0.78 -config $CFG"
run "$L perspective create ls3-persp-security -purpose \"Security view over strategy assertions.\" -confidence 0.76 -config $CFG"
run "$L lens create ls3-lens-strategy -purpose \"Strategy lens mediating the three conflicting perspectives.\" -confidence 0.72 -config $CFG"
note "SP-7 disclosure: the ordering digest below is expected to equal the baseline digest."
run "$L discover -id ls3-discovery-with-perspectives -provider filesystem -location $E"
run "$L discover -class FA-LENS -provider filesystem -location $E"
run "$L query assertion://ls3-product-goal -config $CFG"
run "$L query assertion://ls3-eng-goal -config $CFG"
run "$L query assertion://ls3-sec-goal -config $CFG"

newestate ls4
hdr "LS-4  Family Memory  (competing memories, evidence weighting, confidence layering; SP-1, SP-3, SP-4)"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls4-memory-trip-1998\", \"Statement\": \"The family trip to the coast happened in the summer of 1998.\", \"Fact Status\": \"Supposed\", \"Canonical Confidence\": \"0.55\", \"Perspective Confidence Profiles\": {\"grandad\": \"0.90\", \"aunty\": \"0.40\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls4-memory-trip-1998-evidence-000\"}], \"Provenance\": \"Experiential\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls4-memory-trip-2001\"}], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls4-memory-trip-2001\", \"Statement\": \"The family trip to the coast happened in the summer of 2001.\", \"Fact Status\": \"Supposed\", \"Canonical Confidence\": \"0.80\", \"Perspective Confidence Profiles\": {\"aunty\": \"0.85\", \"grandad\": \"0.30\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls4-memory-trip-2001-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls4-memory-trip-1998\"}], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L lookup ls4- -provider filesystem -location $E"
run "$L assertion show ls4-memory-trip-1998 -config $CFG"
run "$L assertion show ls4-memory-trip-2001 -config $CFG"
run "$L perspective create ls4-persp-grandad -purpose \"Grandad's recollection of the family trip.\" -confidence 0.90 -config $CFG"
run "$L perspective create ls4-persp-aunty -purpose \"Aunty's recollection of the family trip.\" -confidence 0.85 -config $CFG"
note "Disclosure: no highest-confidence retrieval operator exists; discovery ordering is confidence-invariant, shown by the digest below."
run "$L discover -id ls4-discovery-confidence -provider filesystem -location $E"
run "$L query assertion://ls4-memory-trip-1998 -config $CFG"
run "$L query assertion://ls4-memory-trip-2001 -config $CFG"

newestate ls5
hdr "LS-5  Knowledge Evolution  (root-cause hypothesis refinement, UPS-2 lineage, UPS-9 refusal for perspectives)"
run "$L assertion create ls5-hypothesis -statement \"Root-cause hypothesis V1: the outage was caused by a registry cache misconfiguration.\" -confidence 0.60 -config $CFG"
run "$L assertion update ls5-hypothesis -statement \"Root-cause hypothesis V2: the outage was caused by an admission-policy rollback replaying stale records.\" -confidence 0.72 -config $CFG"
run "$L assertion update ls5-hypothesis -statement \"Root-cause hypothesis V3: the outage was caused by an admission-policy rollback replaying stale records, compounded by absent staleness detection.\" -confidence 0.84 -config $CFG"
run "$L assertion show ls5-hypothesis -config $CFG"
run "$L trace assertion://ls5-hypothesis -config $CFG"
run "$L explain assertion://ls5-hypothesis -config $CFG"
run "$L perspective create ls5-persp-incident -purpose \"Incident-review view over the root-cause chain.\" -confidence 0.75 -config $CFG"
note "Expected honest refusal: perspectives are immutable (UPS-9) — knowledge evolution is realised for assertions only."
run "$L perspective update ls5-persp-incident -purpose \"Attempted perspective evolution.\" -config $CFG"
run "$L engram create ls5-engram-outage -perspective ls5-persp-incident -knowledge ls5-hypothesis -confidence 0.79 -config $CFG"
run "$L inspect engram://ls5-engram-outage -config $CFG"

newestate ls6
hdr "LS-6  Chorais Understanding Formation  (signal -> assertion -> perspective -> lens -> understanding -> engram; SP-8 disclosure)"
note "SP-8 disclosure: no Signal record class exists at Register Revision 14; signals enter as operator acts (IR-1 typed refusal)."
run "$L lookup -class SIGNAL -provider filesystem -location $E"
run "$L assertion create ls6-signal-support-volume -statement \"Support volume tripled within one release cycle for the addressing workflows.\" -confidence 0.70 -config $CFG"
run "$L assertion create ls6-signal-defect-clusters -statement \"Two defect clusters concentrate in provider switching documentation.\" -confidence 0.74 -config $CFG"
run "$L discover -id ls6-chorais-request -provider filesystem -location $E"
run "$L perspective create ls6-persp-support -purpose \"Support view: correlate support-volume and defect-cluster signals.\" -confidence 0.78 -config $CFG"
run "$L lens create ls6-lens-support-health -purpose \"Support-health lens over the correlating perspective.\" -confidence 0.71 -config $CFG"
note "Understanding realisation demonstrator: the in-tree echo demonstrator executes the Understanding Artefact lifecycle over a fresh root."
run "cd $REPO && go run ./cmd/understanding -root /tmp/ws14ds/understanding-ls6 -evidence-out /tmp/ws14ds/understanding-ls6-evidence && cd /Users/calum.shaw-mackay/dev/lattice"
note "SP-8 disclosure: engram creation is operator craft through the understanding-event placeholder (fa-understanding-event-000); no re-evaluation machinery exists."
run "$L engram create ls6-engram-support-health -perspective ls6-persp-support -knowledge ls6-signal-support-volume -confidence 0.77 -config $CFG"
run "$L trace engram://ls6-engram-support-health -config $CFG"
run "$L verify engram://ls6-engram-support-health -config $CFG"
run "$L inspect engram://ls6-engram-support-health -config $CFG"
run "$L query assertion://ls6-signal-support-volume -trace -config $CFG"
run "$L explain assertion://ls6-signal-defect-clusters -config $CFG"
run "$L capabilities -provider filesystem -location $E"

newestate ls7
hdr "LS-7  The Meaning of Customer  (definitions vary by perspective; confidence layering; SP-7 disclosure)"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls7-customer-finance\", \"Statement\": \"A customer is any organisation that has generated revenue.\", \"Fact Status\": \"Accepted\", \"Canonical Confidence\": \"0.82\", \"Perspective Confidence Profiles\": {\"finance\": \"0.93\", \"legal\": \"0.40\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls7-customer-finance-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls7-customer-sales\", \"Statement\": \"A customer is any organisation with an active commercial relationship.\", \"Fact Status\": \"Accepted\", \"Canonical Confidence\": \"0.79\", \"Perspective Confidence Profiles\": {\"sales\": \"0.91\", \"finance\": \"0.45\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls7-customer-sales-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls7-customer-support\", \"Statement\": \"A customer is any user consuming support services.\", \"Fact Status\": \"Accepted\", \"Canonical Confidence\": \"0.74\", \"Perspective Confidence Profiles\": {\"support\": \"0.89\", \"sales\": \"0.50\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls7-customer-support-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L registry create -provider filesystem -location $E -payload '{\"revision\": 14, \"type\": \"FA-ASSERTION\", \"object\": {\"Id\": \"ls7-customer-legal\", \"Statement\": \"A customer is any organisation covered by contractual obligations.\", \"Fact Status\": \"Accepted\", \"Canonical Confidence\": \"0.77\", \"Perspective Confidence Profiles\": {\"legal\": \"0.92\", \"support\": \"0.35\"}, \"Evidence\": [{\"target_class\": \"FA-ASSERTION\", \"identifier\": \"ls7-customer-legal-evidence-000\"}], \"Provenance\": \"Declared\", \"Authority\": {\"authority_ref\": \"ECOS-F\", \"regime\": \"organisational\"}, \"Behaviour\": {\"profile\": \"default\"}, \"Perspective Interpretations\": [], \"Derived From\": [], \"Supersedes\": [], \"Contradictions\": [], \"Metadata\": {}, \"Visibility Classification\": \"Standard\"}}'"
run "$L discover -id ls7-discovery-baseline -provider filesystem -location $E"
run "$L lookup ls7- -provider filesystem -location $E"
run "$L perspective create ls7-persp-finance -purpose \"Finance definition of customer.\" -confidence 0.93 -config $CFG"
run "$L perspective create ls7-persp-sales -purpose \"Sales definition of customer.\" -confidence 0.91 -config $CFG"
run "$L perspective create ls7-persp-support -purpose \"Support definition of customer.\" -confidence 0.89 -config $CFG"
run "$L perspective create ls7-persp-legal -purpose \"Legal definition of customer.\" -confidence 0.92 -config $CFG"
note "SP-7 disclosure: the ordering digest below is expected to equal the baseline digest — each definition remains discoverable, but discovery cannot vary by perspective."
run "$L discover -id ls7-discovery-with-perspectives -provider filesystem -location $E"
run "$L discover -class FA-PERSPECTIVE -provider filesystem -location $E"
run "$L query assertion://ls7-customer-finance -config $CFG"
run "$L query assertion://ls7-customer-sales -config $CFG"
run "$L query assertion://ls7-customer-support -config $CFG"
run "$L query assertion://ls7-customer-legal -config $CFG"
run "$L engram create ls7-engram-customer-finance -perspective ls7-persp-finance -knowledge ls7-customer-finance -confidence 0.90 -config $CFG"
run "$L verify engram://ls7-engram-customer-finance -config $CFG"
run "$L explain assertion://ls7-customer-finance -config $CFG"

printf '\n===================================================================\n' >> "$LOG"
printf 'ECOS-F-14-DS Mode B execution complete: LS-1..LS-7\n' >> "$LOG"
printf '===================================================================\n' >> "$LOG"
echo "done: $LOG"
