# Design Concerns
## Documentation Generation Authority Root

**Status:** Canonical  
**Applies To:** Lattice  
**Audience:** Agent Skill harnesses, Documentation Generators, Contributors, Maintainers, Future Documentation Skills

---

# Purpose

This directory contains the authoritative documentation-generation guidance for Lattice.

The files in this directory do not describe:

```text
The Website
```

They describe:

```text
How The Website Should Be Generated
```

and

```text
How Understanding Should Be Represented
```

within the website.

This directory is the canonical root from which all documentation generation should begin.

---

# Documentation Authority Model

Documentation generation follows a strict authority chain.

```text
Design Concerns
        ↓

Architecture
        ↓

Source Code
        ↓

Tests
        ↓

Semantic Content Graph
        ↓

Generated Website
```

Authority always flows downward.

The generated website is never considered a source of truth.

The website is a projection of understanding.

---

# Generator Rule

Any documentation-generation system, automation, agent, or future documentation skill must begin discovery from this directory.

Generators should not infer:

```text
Concepts

Navigation

Audience Structure

Lexicon

Website Layout

Documentation Policy
```

solely from repository contents.

Generation begins here.

---

# Design Philosophy

Lattice documentation should explain:

```text
Understanding
```

before:

```text
Capability
```

before:

```text
Implementation
```

Documentation exists to answer:

```text
What do we currently understand?
```

rather than:

```text
What pages should exist?
```

---

# Core Principles

## Truthfulness

Documentation must represent:

```text
Current State

Observed Behaviour

Implemented Capability

Recorded Understanding
```

only.

Future capability must be clearly labelled.

Unknown is preferable to invented certainty.

---

## Relationships Matter

No page should exist in isolation.

Documentation forms a:

```text
Living Knowledge Topology
```

rather than a collection of independent pages.

---

## Concepts Before Features

Documentation should originate from concepts.

Features and implementation details derive from concepts.

Never reverse this relationship.

---

## Understanding Before Marketing

The website exists to teach understanding.

It does not exist to maximise product claims.

---

# Contents

The current documentation-generation specification consists of:

---

## documentation-invariants.md

Defines:

```text
Generation Rules

Authority Model

Repository Contract

Folder Contract

Truthfulness Rules

Shared Platform Rules
```

This is the highest-priority specification.

---

## semantic-docs-generation.md

Defines:

```text
Documentation Domains

Lexicon Generation

Journey Generation

Story Generation

Pattern Generation

Audience Model

Documentation Templates
```

This document defines what content should exist.

---

## content-graph-updates-spec.md

Defines:

```text
Content Relationships

Documentation Graph

Graph Evolution Rules

Graph Validation

Coverage Metrics

Content Update Behaviour
```

This document defines how content should connect and evolve.

---

## repository-layout-spec.md

Defines:

```text
Website Structure

URLs

Navigation

Templates

Directory Layout

Generated Content Structure
```

This document defines how content is projected into the website.

---

## lattice-theme.md

Defines:

```text
Visual Language

Colour System

Typography

Visual Metaphors

Knowledge Visualisations

Audience Experience
```

This document defines how Lattice should look and feel.

---

# Expected Generation Flow

Documentation generators should follow:

```text
1.
Read Design Concerns

        ↓

2.
Discover Concepts

        ↓

3.
Construct Content Graph

        ↓

4.
Generate Documentation

        ↓

5.
Generate Website

        ↓

6.
Validate Invariants
```

Generation should never begin directly from source code.

---

# Future Skill Integration

Future documentation skills are expected to consume this directory.

Anticipated skills include:

```text
docs-discover

docs-graph

docs-generate

docs-validate
```

The skills should remain project-agnostic.

Project-specific meaning belongs in:

```text
design-concerns/
```

not inside the skills themselves.

---

# Repository Contract

The project owns:

```text
Intent

Meaning

Concepts

Lexicon

Theme

Audience Model

Generation Rules
```

The documentation tooling owns:

```text
Discovery

Graph Construction

Generation

Validation
```

This separation is intentional.

---

# What This Directory Is Not

This directory is not:

```text
Website Content

Marketing Material

User Documentation

API Documentation

Generated Content
```

It is a:

```text
Documentation Constitution
```

for Lattice.

---

# Success Criterion

A future documentation generator should be able to:

```text
Read Only This Directory

Understand What Lattice Is

Understand How Lattice Should Be Explained

Understand How Lattice Should Be Presented

Generate A Coherent Website
```

without relying on undocumented assumptions.

If that remains true, this directory is fulfilling its purpose.

---

# Final Principle

The website is transient.

The generated content is transient.

The content graph is transient.

The understanding expressed within these design concerns is the durable source of truth.

Everything else is a projection.