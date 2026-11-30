DOCUMENTATION-INVARIANTS-01
Documentation Generation Invariants
Status

Canonical

Priority

Highest

This document overrides all other website generation guidance.

If any instruction conflicts with this document:

This document wins.

1. Root Path Invariant

All generated website content shall originate from:

<project>/design-concerns/


This is the canonical website-generation root.

No generator shall infer:

Website structure

Documentation structure

Navigation

Concept hierarchy


from repository contents alone.

Generation must begin from:

design-concerns/lattice/


and expand outward.

2. Documentation Is Evidence

The website is not documentation of intent.

The website is documentation of:

Implemented Capability

Recorded Concept

Ratified Understanding

Observed Behaviour


Only.

3. Truthfulness Invariant

Prefer:

Unknown


over:

Invented
Estimated
Assumed
Marketing-Friendly


Always.

If implementation status cannot be established:

Render:

Unknown


or:

Not Yet Determined

4. Capability Claim Invariant

Documentation may only claim:

Implemented

Observed

Verified

Evidence Supported


capabilities.

Future capabilities must never be presented as:

Current

Available

Supported

5. Future State Invariant

Future intent must be explicitly marked.

Approved labels:

Proposed

Planned

Candidate

Experimental

Draft

Future Direction


Forbidden:

Future capability presented
as current capability.

6. Architecture Invariant

Architecture documents describe:

Current Architecture


first.

Future architecture second.

Order:

Current

Problems

Candidate Direction

Future Vision


Never reverse this order.

7. Design Language Invariant

The canonical colour system is:

Void Navy:
#061326

Deep Ocean:
#0F2747

Lattice Silver:
#DCE8F0

Structural Steel:
#92A8BD

Assertion Cyan:
#55D8FF

Understanding Violet:
#8B7DFF

Confidence Gold:
#F5C85A

Tension Amber:
#FF8A65


These colours are platform-level documentation colours.

Future products inherit them unless explicitly overridden.

8. Knowledge Before Product

Documentation should explain:

Concept

before

Capability

before

Implementation


Always.

9. Audience Before Technology

Pages should answer:

Why does this matter?


before:

How does it work?

10. Evidence Before Marketing

Generators shall prefer:

Example

Evidence

Implementation

Reference


over:

Claims

Vision Statements

Marketing Copy

11. Derived Documentation Invariant

Generated content must be reproducible.

Generators should be capable of:

Delete Generated Content

Rebuild Generated Content


from:

Source Documentation

Codebase

Recorded Evidence


without manual editing.

12. Documentation Classification

Every page must belong to one classification:

Concept

Pattern

Journey

Story

Reference

Architecture

Proposal


No unclassified content.

13. Proposal Separation Invariant

Proposal content must never appear inside:

Reference

Implementation

Current State


sections.

Proposal content belongs only within:

Proposal


classified documents.

14. Regeneration Invariant

Every generated artifact must identify:

Source Documents

Generation Date

Generator


Example:

generated_from:
  - semantic-docs-generation.md
  - content-graph-updates-spec.md

generated:
  2026-11-24

generator:
  github-copilot

15. Content Freshness Invariant

Generated pages should contain:

Last Regenerated

Source Commit

Source Revision


metadata.

Stale content should be detectable.

16. Canonical Concepts Invariant

The generator may extend concepts.

It may not redefine:

Assertion

Evidence

Confidence

Perspective

Lens

Engram

Relationship

Topology

Tension

Understanding


without updating the lexicon.

17. Unknown State Invariant

Unknown is a valid outcome.

Documentation should explicitly support:

Unknown

Unimplemented

Unresolved

Disputed


states.

18. Copilot Generation Invariant

GitHub Copilot should act as:

Curator


not:

Author


It should:

Discover

Connect

Summarise

Organise


not invent.

19. Website Evolution Invariant

The website evolves through:

Understanding Change


not:

Design Change


The content graph drives the site.

The site does not drive the content graph.

20. Product Boundary Invariant

The website system is shared by:

Lattice

Chorais

Chord

Future Systems


Each product shall define:

Theme

Lexicon

Journeys

Concepts


but all products inherit:

Documentation Invariants

Content Graph Rules

Generation Rules


from this document.


# Appendix E
# Documentation Authority & Folder Contract

## Status

Canonical

## Priority

Highest

This section defines the physical repository structure used by all documentation-generation tooling.

All documentation-generation agents, skills and automation must comply with this contract.

---

# E.1 Documentation Authority Model

Documentation generation follows a strict authority chain.

```text
Code
    +
ADRs
    +
Design Concerns
    +
Recorded Evidence
        ↓

Semantic Content Graph
        ↓

Generated Website
        ↓

User Experience
```

Authority flows downward only.

The website is never considered an authoritative source.

---

# E.2 Canonical Source Location

Every project participating in documentation generation must expose:

```text
<project>/design-concerns/
```

This directory is the authoritative source of documentation-generation policy.

Examples:

```text
lattice/design-concerns/

chorais/design-concerns/

chord/design-concerns/
```

Documentation generators shall begin discovery here.

---

# E.3 Required Source Structure

Every project must contain:

```text
<project>/

├── design-concerns/
├── docs/
├── src/
├── tests/
└── ...
```

The generator may consume information from:

```text
design-concerns/
docs/
src/
tests/
```

but generation policy originates exclusively from:

```text
design-concerns/
```

---

# E.4 Website Output Location

Generated documentation shall be emitted into:

```text
website/<project>/generated/
```

Example:

```text
website/lattice/generated/

website/chorais/generated/

website/chord/generated/
```

---

# E.5 Generated Content Ownership

Everything beneath:

```text
website/<project>/generated/
```

is:

```text
Machine Owned
Fully Regeneratable
Disposable
```

Generators may:

```text
Create

Replace

Delete

Regenerate
```

content in this location.

---

# E.6 Human Content Ownership

Human-authored website content shall exist beneath:

```text
website/<project>/custom/
```

Example:

```text
website/lattice/custom/
```

This area is:

```text
Human Owned
Non-Regeneratable
Persistent
```

Generators shall never overwrite content in this location.

---

# E.7 Website Root Ownership

Project root pages:

```text
website/<project>/index.md

website/<project>/landing/
```

remain human-managed unless explicitly designated as generated.

Generators must not assume ownership.

---

# E.8 Semantic Graph Output

Documentation generation shall produce semantic artefacts.

Location:

```text
<project>/design-concerns/generated/
```

Required outputs:

```text
content-graph.json

navigation-model.json

coverage-report.json

generation-manifest.json
```

Optional outputs:

```text
orphan-concepts.json

audience-coverage.json

journey-report.json

pattern-report.json
```

These artefacts are machine-generated.

---

# E.9 Generation Manifest

Every generation pass must create:

```text
generation-manifest.json
```

Containing:

```json
{
  "project": "lattice",
  "generated_by": "docs-generate",
  "generated_at": "timestamp",
  "source_revision": "commit",
  "content_graph_revision": "revision"
}
```

Generated website content must be traceable to its source inputs.

---

# E.10 Supported Generation Pipeline

The canonical pipeline is:

```text
docs-discover
        ↓
docs-graph
        ↓
docs-generate
        ↓
docs-validate
```

---

# E.11 Discovery Responsibilities

docs-discover must inspect:

```text
ADRs

Design Concerns

Concept Documents

Architecture Documents

Examples

Stories

Reference Sources
```

and identify:

```text
Concepts

Patterns

Journeys

Stories

References
```

---

# E.12 Content Graph Responsibilities

docs-graph must construct:

```text
Relationships

Clusters

Audience Mappings

Journey Mappings

Pattern Mappings
```

before any website content is generated.

---

# E.13 Website Generation Responsibilities

docs-generate must produce:

```text
Navigation

Concept Pages

Audience Pages

Journey Pages

Story Pages

Pattern Pages

Reference Pages
```

from the semantic graph.

Direct generation from source files is prohibited.

---

# E.14 Validation Responsibilities

docs-validate must verify:

```text
Invariant Compliance

Broken Links

Graph Connectivity

Audience Coverage

Orphan Concepts

Missing Examples

Missing Diagrams

Missing Relationships
```

before publication.

---

# E.15 Regeneration Invariant

The following operation must always be possible:

```text
Delete:

website/<project>/generated/

Rebuild:

website/<project>/generated/
```

using only:

```text
Project Sources

Design Concerns

Content Graph
```

No manual intervention should be required.

---

# E.16 Multi-Project Invariant

The website platform is shared.

Projects may include:

```text
Lattice

Chorais

Chord

Future Systems
```

Each project defines:

```text
Theme

Lexicon

Concepts

Audience Journeys
```

Independently.

All projects inherit:

```text
Documentation Invariants

Graph Rules

Generation Rules

Validation Rules
```

from the shared documentation system.

---

# E.17 Documentation Sources Of Truth

The following precedence order shall apply:

```text
1.
Design Concerns

2.
Architecture Records

3.
Source Code

4.
Tests

5.
Generated Documentation

6.
Website Content
```

When conflicts occur:

```text
Higher Authority Wins.
```

---

# E.18 Generator Behaviour Rule

Documentation generators are:

```text
Curators
```

not:

```text
Inventors
```

They may:

```text
Discover

Connect

Summarise

Visualise
```

They must not:

```text
Invent Capabilities

Invent Features

Invent Implementations

Invent Roadmaps
```

Documentation must remain rooted in demonstrable reality.

---

# Final Repository Principle

```text
Design Concerns
    define intent

Semantic Graph
    defines understanding

Generated Website
    projects understanding

Custom Website Content
    enhances presentation
```

The generated website is therefore always a projection of understanding rather than a manually-maintained collection of pages.