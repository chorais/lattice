// Package postgres implements the ECOS-F:2:3 PostgreSQL persistence
// provider: the second portability test of the Lattice persistence
// architecture, proving that a network-capable relational engine satisfies
// the same contract-derived behaviour as the certified filesystem baseline
// and the SQLite provider (ECOS-F:2:1/ECOS-F:2:2) without provider-specific
// contract interpretation (E2-R1; ECOS-F:2:3-AC14).
//
//	ADR-0140 → Canonical Contract Register → generated types →
//	postgres provider → persistence → retrieval → validation
//
// Validation authority is exclusively the generated contract layer
// (internal/contract/gen). The provider adds no semantic rules of its own
// (ADR-0140 D-5: Schema is not Governance; IA-01 §5.2: silent adaptation is
// prohibited). Behaviour mirrors the WP-05 filesystem provider and the
// ECOS-F:2:2 SQLite provider surface for semantics: ET-1 fail closed on
// non-conformance and on duplicate identity (IA-01 §9.3), ET-2 explicit
// degradation on absent records, byte-identical retrieval, and retrieval
// revalidation (invalid stored records are never returned).
//
// Unlike the file-based providers, the storage location of this provider is
// a database, not a directory: Open takes a PostgreSQL connection string.
// Provider-owned test databases are provisioned and disposed through
// Provision and DropDatabase (ECOS-F:2:3 Technical Environment Note:
// provider-owned, reproducible, disposable, non-authoritative).
package postgres

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/chorais/lattice/internal/authoritytrust"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/admission"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	_ "github.com/jackc/pgx/v5/stdlib" // pure-Go PostgreSQL driver, registers "pgx"
)

// schemaVersion guards the storage schema; a change that breaks existing
// stores must increment it.
const schemaVersion = 1

// schema is the ECOS-F:2:3 PostgreSQL storage schema (deliverable D-2):
//
//	schema_meta   provider-owned, non-authoritative schema bookkeeping
//	records       authoritative record documents, keyed by (class, id)
//	              (IR-1 identity: contract class + record identity)
//
// records.document stores the exact persisted bytes as BYTEA; byte-identity
// of the round trip is a conformance requirement (E2-R1 measured surface),
// so no normalisation, re-encoding or annotation of documents takes place.
// The schema deliberately carries no wall-clock columns: record content is
// exactly what the contract layer admitted, nothing more (determinism
// discipline from ECOS-F:1 D-2 of TA-04).
const schema = `
CREATE TABLE IF NOT EXISTS schema_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS records (
    class    TEXT NOT NULL,
    id       TEXT NOT NULL,
    document BYTEA NOT NULL,
    PRIMARY KEY (class, id)
);
`

// Provider is the PostgreSQL persistence provider (IA-01 inline storage
// class). It is a single-node provider: no transactions across records,
// snapshots or replication — declared honestly through Capabilities
// (IA-01 §14).
type Provider struct {
	db *sql.DB
}

// Open adopts (or initialises the schema of) an existing PostgreSQL
// database addressed by dsn. Unlike the file-based providers, the provider
// root is a connection string — the storage location is a database, not a
// directory (IA-01 location-independence of identity is unaffected).
func Open(dsn string) (*Provider, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, store.ET1("open", "", "", "provider connection string must not be empty")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, store.ET1("open", "", "", "open postgres database: "+err.Error())
	}
	p := &Provider{db: db}
	if err := p.init(); err != nil {
		db.Close()
		return nil, err
	}
	return p, nil
}

// init creates the schema (idempotent) and records the schema version.
func (p *Provider) init() error {
	if _, err := p.db.Exec(schema); err != nil {
		return store.ET1("open", "", "", "create schema: "+err.Error())
	}
	var version int
	err := p.db.QueryRow(`SELECT value FROM schema_meta WHERE key = 'schema_version'`).Scan(&version)
	switch {
	case err == sql.ErrNoRows:
		if _, err := p.db.Exec(`INSERT INTO schema_meta (key, value) VALUES ('schema_version', $1)`, fmt.Sprint(schemaVersion)); err != nil {
			return store.ET1("open", "", "", "record schema version: "+err.Error())
		}
	case err != nil:
		return store.ET1("open", "", "", "read schema version: "+err.Error())
	case version != schemaVersion:
		return store.ET1("open", "", "", fmt.Sprintf("storage schema version %d does not match provider schema version %d", version, schemaVersion))
	}
	return nil
}

// Close releases the database handle.
func (p *Provider) Close() error {
	return p.db.Close()
}

// SchemaVersion reports the storage schema version.
func (p *Provider) SchemaVersion() int { return schemaVersion }

// Capabilities declares the ECOS-F:2:3 PostgreSQL provider's honest
// capability surface (IA-01 §14). The engine supports transactions, but the
// provider surface is single-record atomic only (IA-01 §10.1 satisfied;
// §10.2 multi-record discipline not exposed) — matching the filesystem and
// SQLite providers' declared surface so equivalence comparison is not
// confused by capability drift.
func (p *Provider) Capabilities() store.Capabilities {
	return store.Capabilities{
		SupportsTransactions:          false, // single-record atomicity only (IA-01 §10.1 satisfied; §10.2 not)
		SupportsSnapshots:             false, // ADR-0137 surface, standing pause
		SupportsBackup:                false,
		SupportsRestore:               false,
		SupportsReplication:           false,
		SupportsExternalisedStorage:   false, // inline storage class only (IA-01 §6.2)
		SupportsSharding:              false, // placement is a standing pause (TA-01 D-7)
		SupportsCompression:           false,
		SupportsEncryption:            false,
		SupportsOptimisticConcurrency: false, // version conflict discipline deferred with the IA-01 Record Envelope
		SupportsEnumeration:           true,  // Scoped Read-Path Enumeration (ECOS-F:6:1): read-only, additive, per-class listing
		SupportsGeneralEnumeration:    true,  // General Enumeration (ECOS-F:11 GE-11): all-classes listing composes over the per-class surface
		SupportsRepositoryIndex:       false, // ECOS-F:11 IDX-9: no provider-side index; realised by the additive repository layer
		SupportsRegistryMode:          false, // ECOS-F:11 RM-4: raw admission performs no register-revision gating; realised by the additive repository layer
	}
}

// Persist validates the document against the generated contract layer and,
// only if conformant, atomically persists it keyed by (class, id). The
// admission sequence is the canonical named pipeline
// (internal/store/admission; ADR-0154 D-2): construct → ingest → validate →
// arbitrate → coerce; the provider supplies its arbitrate-stage gate and
// commits the admitted record. Behaviour mirrors the filesystem and SQLite
// providers exactly:
//
//   - validation failure (any violation) → ET-1 fail closed with the first
//     violation's rule identity; nothing written
//   - envelope/identity extraction failure → ET-1 fail closed
//   - record already exists → ET-1 fail closed (no silent overwrite; IA-01
//     §9.3 conflict discipline)
//   - success → record persisted atomically (single INSERT, IA-01 §10.1)
func (p *Provider) Persist(document []byte) (store.RecordRef, error) {
	out, err := admission.Pipeline{Arbitration: p.arbitrate, AuthorityTrustGate: authoritytrust.AdmitGate}.Run(document)
	if err != nil {
		return store.RecordRef{}, err
	}
	if _, err := p.db.Exec(`INSERT INTO records (class, id, document) VALUES ($1, $2, $3)`, out.Ref.Class, out.Ref.ID, out.Document); err != nil {
		return store.RecordRef{}, store.ET1("persist", "", "", "insert record: "+err.Error())
	}
	return out.Ref, nil
}

// arbitrate is the provider's arbitrate-stage gate for the named admission
// pipeline: the (class, id) primary-key reference guard and the
// duplicate-identity fail-closed discipline (IA-01 §9.3). The fail-closed
// detail is provider-specific by design, which is why the gate body stays
// provider-local.
func (p *Provider) arbitrate(ref store.RecordRef) error {
	if err := validateRef(ref); err != nil {
		return err
	}
	// Existence check: the surface is single-record atomic, so
	// check-then-insert carries no race beyond what the file-based
	// providers' stat-then-write carries.
	exists, err := p.Exists(ref)
	if err != nil {
		return err
	}
	if exists {
		return store.ET1("persist", "", "", "record already exists: "+ref.String())
	}
	return nil
}

// Retrieve returns the persisted document bytes for the reference. Behaviour
// mirrors the filesystem and SQLite providers exactly:
//
//   - malformed reference → ET-1 fail closed
//   - record absent → ET-2 explicit degradation (type-distinguishable; never
//     a success-shaped empty result)
//   - stored document fails validation → ET-1 fail closed: a stored record
//     that no longer conforms is never returned
//   - success → the exact persisted bytes (byte-identity, E2-R1 surface)
func (p *Provider) Retrieve(ref store.RecordRef) ([]byte, error) {
	if err := validateRef(ref); err != nil {
		return nil, err
	}
	var document []byte
	err := p.db.QueryRow(`SELECT document FROM records WHERE class = $1 AND id = $2`, ref.Class, ref.ID).Scan(&document)
	switch {
	case err == sql.ErrNoRows:
		return nil, store.ET2("retrieve", "record not found: "+ref.String())
	case err != nil:
		return nil, store.ET1("retrieve", "", "", "read record: "+err.Error())
	}
	if ok, violations := gen.ValidateLatticeDocument(document); !ok {
		v := violations[0]
		return nil, store.ET1("retrieve", v.Rule, v.Field, "stored record failed retrieval validation: "+v.Detail)
	}
	return document, nil
}

// Exists reports whether the record is present, without validation (presence
// is a resolution concern, not a conformance concern) — mirroring the
// filesystem and SQLite providers.
func (p *Provider) Exists(ref store.RecordRef) (bool, error) {
	if err := validateRef(ref); err != nil {
		return false, err
	}
	var one int
	err := p.db.QueryRow(`SELECT 1 FROM records WHERE class = $1 AND id = $2`, ref.Class, ref.ID).Scan(&one)
	switch {
	case err == sql.ErrNoRows:
		return false, nil
	case err != nil:
		return false, store.ET1("exists", "", "", "query record: "+err.Error())
	}
	return true, nil
}

// Enumerate lists the persisted record references of one contract class in
// the canonical enumeration order (store.LessRecordRef). Read-only: the
// operation writes nothing, creates no index and paginates nothing
// (ECOS-F:6 Scoped Read-Path Enumeration). The SQL read carries no ORDER BY
// sort authority: rows are re-ordered through the shared comparator so the
// outcome is byte-wise identical to the other providers regardless of engine
// collation. Behaviour mirrors the filesystem and SQLite providers exactly:
// undeclared capability → ET-2; malformed class → ET-1; class with no
// persisted records → empty set (legitimate, deterministic); success →
// references in canonical order.
func (p *Provider) Enumerate(class string) ([]store.RecordRef, error) {
	if err := store.CheckEnumerationCapability(p.Capabilities()); err != nil {
		return nil, err
	}
	if err := store.ValidateEnumerationClass(class); err != nil {
		return nil, err
	}
	rows, err := p.db.Query(`SELECT id FROM records WHERE class = $1`, class)
	if err != nil {
		return nil, store.ET1("enumerate", "", "", "query class records: "+err.Error())
	}
	defer rows.Close()
	refs := []store.RecordRef{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, store.ET1("enumerate", "", "", "scan record identity: "+err.Error())
		}
		refs = append(refs, store.RecordRef{Class: class, ID: id})
	}
	if err := rows.Err(); err != nil {
		return nil, store.ET1("enumerate", "", "", "iterate class records: "+err.Error())
	}
	store.SortRecordRefs(refs)
	return refs, nil
}

// validateRef guards the class/id mapping: empty components or identity
// shapes that cannot be storage keys are structural failures (ET-1) — the
// same admission rule the file-based providers apply to their path/row
// mapping, applied here to the (class, id) primary key so behaviour is
// equivalent across providers.
func validateRef(ref store.RecordRef) error {
	if ref.Class == "" || ref.ID == "" {
		return store.ET1("ref", "", "", "record reference must carry class and identity")
	}
	for _, part := range []string{ref.Class, ref.ID} {
		if strings.ContainsAny(part, "/\\") || part == ".." || strings.HasPrefix(part, ".") {
			return store.ET1("ref", "", "", "record reference contains an unsafe identity component: "+part)
		}
	}
	return nil
}

// BaseDSNEnv is the environment variable holding the base (maintenance)
// connection string used to provision provider-owned certification
// databases. It defaults to the state produced by a plain local PostgreSQL
// installation: local TCP with trust auth, maintenance database "postgres".
const BaseDSNEnv = "LATTICE_PG_BASE_DSN"

// DefaultBaseDSN is the default maintenance connection string.
const DefaultBaseDSN = "postgres://127.0.0.1:5432/postgres?sslmode=disable"

// BaseDSN returns the maintenance connection string from BaseDSNEnv or the
// DefaultBaseDSN.
func BaseDSN() string {
	if v := os.Getenv(BaseDSNEnv); v != "" {
		return v
	}
	return DefaultBaseDSN
}

// certDBPrefix prefixes every provider-owned certification database name.
const certDBPrefix = "lattice_cert_"

// Provision creates a fresh provider-owned certification database named
// name (which must be safe as a PostgreSQL identifier) from the maintenance
// connection at baseDSN, connects to it, and applies the storage schema.
// The database is disposable: call DropDatabase with the same baseDSN and
// name when done (ECOS-F:2:3 Technical Environment Note — provider-owned,
// reproducible, disposable, non-authoritative).
func Provision(baseDSN, name string) (*Provider, error) {
	if strings.TrimSpace(baseDSN) == "" {
		return nil, store.ET1("provision", "", "", "maintenance connection string must not be empty")
	}
	if err := checkDBName(name); err != nil {
		return nil, err
	}
	if err := createDatabase(baseDSN, name); err != nil {
		return nil, err
	}
	db, err := openDatabase(baseDSN, name)
	if err != nil {
		return nil, err
	}
	p := &Provider{db: db}
	if err := p.init(); err != nil {
		db.Close()
		return nil, err
	}
	return p, nil
}

// ProvisionEphemeral provisions a uniquely named certification database
// (prefix lattice_cert_) and returns the provider together with the
// generated name for later disposal.
func ProvisionEphemeral(baseDSN string) (*Provider, string, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, "", store.ET1("provision", "", "", "generate certification database name: "+err.Error())
	}
	name := certDBPrefix + hex.EncodeToString(raw[:])
	p, err := Provision(baseDSN, name)
	return p, name, err
}

// DropDatabase disposes a provider-owned certification database.
func DropDatabase(baseDSN, name string) error {
	if err := checkDBName(name); err != nil {
		return err
	}
	admin, err := sql.Open("pgx", baseDSN)
	if err != nil {
		return store.ET1("drop", "", "", "open maintenance connection: "+err.Error())
	}
	defer admin.Close()
	// WITH (FORCE) terminates any remaining connections (PostgreSQL 13+).
	if _, err := admin.Exec(fmt.Sprintf(`DROP DATABASE IF EXISTS %s WITH (FORCE)`, name)); err != nil {
		return store.ET1("drop", "", "", fmt.Sprintf("drop certification database %s: %s", name, err.Error()))
	}
	return nil
}

// createDatabase creates database name on the server addressed by baseDSN
// from the maintenance connection. CREATE DATABASE cannot run inside a
// transaction, so it is issued as a plain statement; existence is not
// pre-checked — a duplicate creation is an ET-1 (provider-owned databases
// are uniquely named by ProvisionEphemeral).
func createDatabase(baseDSN, name string) error {
	admin, err := sql.Open("pgx", baseDSN)
	if err != nil {
		return store.ET1("provision", "", "", "open maintenance connection: "+err.Error())
	}
	defer admin.Close()
	if _, err := admin.Exec(fmt.Sprintf(`CREATE DATABASE %s`, name)); err != nil {
		return store.ET1("provision", "", "", fmt.Sprintf("create certification database %s: %s", name, err.Error()))
	}
	return nil
}

// openDatabase connects to database name on the server addressed by
// baseDSN, which must already exist (create it with createDatabase).
func openDatabase(baseDSN, name string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(baseDSN)
	if err != nil {
		return nil, store.ET1("open", "", "", "parse maintenance connection string: "+err.Error())
	}
	cfg.Database = name
	// RegisterConnConfig returns a DSN bound to the registered config; the
	// "pgx" driver resolves it back to the parsed connection config.
	registered := stdlib.RegisterConnConfig(cfg)
	db, err := sql.Open("pgx", registered)
	if err != nil {
		return nil, store.ET1("open", "", "", "open postgres database: "+err.Error())
	}
	return db, nil
}

// checkDBName rejects names that are not safe, provider-owned identifiers.
func checkDBName(name string) error {
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, "\"'`;\\ \t\n") || !strings.HasPrefix(name, certDBPrefix) {
		return store.ET1("provision", "", "", "certification database name must be a safe provider-owned identifier ("+certDBPrefix+"*): "+name)
	}
	return nil
}
