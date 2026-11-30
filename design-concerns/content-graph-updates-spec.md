# LATTICE-WEB-GRAPH-01
# Content Graph & Documentation Evolution Specification

**Status:** Canonical Specification  
**Audience:** GitHub Copilot, Documentation Authors, Content Generators, Maintainers  
**Purpose:** Define how documentation content is connected, evolved, validated and expanded over time.

---

# 1. Purpose

Lattice documentation is not a hierarchy of pages.

Lattice documentation is a:

```text
Knowledge Graph
```

consisting of:

- concepts
- journeys
- stories
- patterns
- topologies
- references
- examples

The website is a projection of this graph.

---

# 2. Fundamental Principle

## Understanding Is Connected

No content exists in isolation.

Every document must participate in:

```text
Understanding
```

through relationships to other documents.

---

# 3. Content Graph Model

```text
Foundation
      │
      ▼

Concepts
      │
      ▼

Patterns
      │
      ▼

Journeys
      │
      ▼

Stories
      │
      ▼

Examples

      │

Reference
```

Reference documentation depends on concepts.

Concepts do not depend on reference documentation.

---

# 4. Node Types

The graph consists of six primary node categories.

---

## Foundation

Defines:

```text
Why Lattice Exists
```

Examples:

```text
Mental Model

Design Principles

Assertions About Lattice

Non Goals
```

---

## Concept

Defines:

```text
Vocabulary
```

Examples:

```text
Assertion

Evidence

Confidence

Perspective
```

---

## Pattern

Defines:

```text
Recurring Shapes
```

Examples:

```text
Consensus

Knowledge Drift

Conflict

Emergence
```

---

## Journey

Defines:

```text
User Experience
```

Examples:

```text
Researcher

Engineer

Organisation
```

---

## Story

Defines:

```text
Narrative Understanding
```

Examples:

```text
Two Architects Disagree

Confidence Is Not Truth
```

---

## Reference

Defines:

```text
Implementation
```

Examples:

```text
API

CLI

Configuration
```

---

# 5. Graph Relationship Rules

---

## Foundation → Concepts

Every concept must link to at least:

```text
1 Foundation document
```

---

## Concepts → Concepts

Every concept must link to:

```text
Minimum:
    3 Concepts

Target:
    5 Concepts
```

---

## Concepts → Patterns

Every concept should participate in:

```text
Minimum:
    1 Pattern
```

---

## Concepts → Journeys

Every concept must appear in:

```text
Minimum:
    1 Journey
```

---

## Journeys → Stories

Every journey must reference:

```text
Minimum:
    2 Stories
```

---

## Stories → Concepts

Every story must demonstrate:

```text
Minimum:
    3 Concepts
```

---

## References → Concepts

Every reference page must link to:

```text
Minimum:
    1 Concept
```

---

# 6. Relationship Types

The graph should explicitly model:

---

## Supports

```text
Evidence
    supports
Assertion
```

---

## Challenges

```text
Evidence
    challenges
Assertion
```

---

## Depends On

```text
Journey
    depends on
Concept
```

---

## Demonstrates

```text
Story
    demonstrates
Concept
```

---

## Implements

```text
API
    implements
Concept
```

---

## Related To

```text
Concept
    related to
Concept
```

---

# 7. Minimum Graph Density

Every content node must maintain:

```text
Minimum Degree:
    3
```

Meaning:

```text
3 linked relationships
```

minimum.

---

# 8. Knowledge Topology Requirements

The graph should naturally form:

---

## Clusters

Examples:

```text
Confidence Cluster

Evidence Cluster

Perspective Cluster

Engram Cluster
```

---

## Bridges

Concepts connecting clusters.

Examples:

```text
Understanding

Relationship

Narrative
```

---

## Hubs

High-connectivity nodes.

Examples:

```text
Assertion

Evidence

Confidence
```

---

# 9. Semantic Expansion Rules

When a new concept appears:

---

## Step 1

Create:

```text
Concept Page
```

---

## Step 2

Identify:

```text
3+ Related Concepts
```

---

## Step 3

Identify:

```text
1+ Related Pattern
```

---

## Step 4

Identify:

```text
1+ Related Journey
```

---

## Step 5

Generate:

```text
Concept Diagram
```

---

## Step 6

Create:

```text
Story Candidate
```

if no narrative example exists.

---

# 10. Semantic Drift Detection

The documentation system should detect:

---

## Orphaned Concepts

Concept with:

```text
No incoming links
```

or

```text
No outgoing links
```

---

## Isolated Journeys

Journey with:

```text
Less than 5 concept references
```

---

## Feature Bias

Reference documentation appearing without:

```text
Concept linkage
```

---

## Circular Definitions

Concepts defined only by each other.

---

# 11. Content Evolution Workflow

Every content change must trigger graph analysis.

---

## Concept Changed

Re-evaluate:

```text
Patterns

Journeys

Stories

References
```

linked to the concept.

---

## Pattern Changed

Re-evaluate:

```text
Stories

Journeys
```

using that pattern.

---

## Journey Changed

Re-evaluate:

```text
Stories

Examples

Audience Pages
```

---

## Reference Changed

Re-evaluate:

```text
Concept Links
```

only.

References must not drive conceptual change.

---

# 12. Documentation Lifecycle

Each document exists in one state:

---

## Draft

```text
Authoring
```

---

## Connected

```text
Relationship Complete
```

---

## Validated

```text
Quality Gate Passed
```

---

## Canonical

```text
Stable Core Knowledge
```

---

## Retired

```text
Historical
```

---

# 13. Canonical Content Classes

Certain content should become:

```text
Canonical Nodes
```

Examples:

```text
Assertion

Evidence

Confidence

Perspective

Understanding

Relationship
```

These are foundational and should be stable.

---

# 14. Story Generation Rules

Every significant concept requires:

```text
Minimum:
    3 Stories

Target:
    5 Stories
```

Stories should cover:

```text
Success

Failure

Conflict

Emergence

Unexpected Outcome
```

---

# 15. Audience Coverage Matrix

Every concept should be consumable by:

```text
Individual

Researcher

Engineer

Architect

Team Lead

Executive
```

through either:

```text
Journey
```

or

```text
Story
```

coverage.

---

# 16. Site Navigation Generation

Navigation should be generated from the graph.

Priority order:

```text
Audience
    →
Concept
        →
Journey
            →
Story
                →
Reference
```

Never:

```text
Reference
    →
Concept
```

---

# 17. Content Graph Metrics

The site generator should calculate:

---

## Concept Coverage

```text
How many concepts exist?
```

---

## Relationship Density

```text
Average links per node
```

---

## Audience Coverage

```text
Which audiences are served?
```

---

## Story Coverage

```text
Which concepts lack stories?
```

---

## Pattern Coverage

```text
Which concepts lack patterns?
```

---

# 18. Copilot Content Generation Workflow

When GitHub Copilot discovers a new concept:

```text
Create Concept

Link Concept

Generate Diagram

Generate Examples

Identify Story Opportunities

Update Journey References

Update Pattern References

Update Navigation
```

All steps are mandatory.

---

# 19. Anti-Patterns

The generator must avoid:

---

## Documentation Islands

Pages with no meaningful relationships.

---

## Reference-First Design

Starting with APIs.

---

## Feature-Centric Structure

Organising around implementation.

---

## Duplicate Concepts

Different names for the same idea.

---

## Unanchored Stories

Stories with no concept references.

---

# 20. Success Criterion

The graph is healthy when:

```text
A visitor can start anywhere
and discover understanding
through relationships.
```

Visitors should feel:

```text
Guided Through Knowledge
```

rather than:

```text
Navigating Documentation
```

---

# Final Principle

The Lattice website is not just a collection of pages.

The Lattice website is:

```text
A Living Knowledge Topology
```

The purpose of GitHub Copilot is not just to generate documentation.

The purpose of GitHub Copilot is to continuously cultivate and evolve this topology as understanding grows.