LATTICE-WEB-GEN-01
Semantic Documentation Generation Specification


and I'd make it a first-class repository artefact.

LATTICE-WEB-GEN-01
Semantic Documentation Generation Specification
Purpose

This document defines how documentation for Lattice is generated, evolved and maintained.

It is intended for:

GitHub Copilot
Documentation generators
AI assistants
Human contributors

This specification defines:

What content should exist.

How content should be structured.

How content should relate.

How content should evolve.

Principle One
Documentation Represents Understanding

Documentation is not:

A collection of pages.


Documentation is:

The visible projection of understanding.


Every document should answer:

What do we currently understand?


rather than:

What text should exist?

Principle Two
Concepts Before Features

Content generation shall begin from:

Concepts


before:

Capabilities


before:

Implementation


The order is:

Concept
    →
Capability
        →
Implementation
            →
Reference


Never reverse this order.

Knowledge Domains

The website shall be generated from five semantic domains.

Domain 1
Foundation

Questions:

What is Lattice?

Why does it exist?

What problems does it solve?


Target size:

10-20 pages

Domain 2
Lexicon

Questions:

What vocabulary does Lattice use?


Target size:

25-75 concepts


with future growth expected.

Domain 3
Journeys

Questions:

How does someone use Lattice?


Target size:

10-20 journeys

Domain 4
Patterns

Questions:

What recurring structures exist?


Target size:

20-40 patterns

Domain 5
Reference

Questions:

How is Lattice implemented?


Generated from source.

Lexicon Generation Rules

Every lexicon entry must follow the same structure.

Definition

Maximum:

1 paragraph


Simple language.

Why It Exists

Answer:

Why does Lattice need this concept?

What It Is Not

Mandatory.

Example:

Confidence

is not

Truth.

Relationships

Minimum:

3


linked concepts.

Scenarios

Minimum:

2


examples.

One:

Human Example


One:

Organisational Example

Canonical Diagram

Required.

May be:

SVG

Mermaid

ASCII

Example Entry Size

Target:

400-1200 words


per concept.

Required Initial Lexicon

GitHub Copilot shall always generate documentation for:

Assertion
Evidence
Confidence
Perspective
Lens
Relationship
Knowledge
Understanding
Engram
Topology
Cluster
Narrative
Tension
Conflict
Resolution
Belief
Context
Signal
Observation
Provenance
Memory
Consensus
Dissonance
Evolution


before generating additional concepts.

Audience Model

The site is generated for distinct audiences.

Each audience receives:

Goals
Problems
Examples
Capabilities
References

Required Audience Set
Individual

Questions:

What do I know?

What am I learning?

How confident am I?

Researcher

Questions:

What evidence exists?

What theories compete?

What remains unresolved?

Engineer

Questions:

Why was this decision made?

What assumptions exist?

Architect

Questions:

How do viewpoints differ?

Where does conflict exist?

Team Lead

Questions:

Does the team share understanding?

Executive

Questions:

What is the organisation confident about?

Governance

Questions:

What evidence supports this position?

AI Builder

Questions:

How can AI systems consume Lattice?

Integrator

Questions:

How does Lattice fit into an existing ecosystem?

User Journey Generation Rules

Every journey must include:

Goal

What is the audience trying to accomplish?

Problem

What prevents them?

Discovery

How do they encounter Lattice?

Adoption

How do they begin using it?

Maturity

How does usage evolve?

Outcome

What changes?

Related Concepts

Minimum:

5


lexicon links.

Related Patterns

Minimum:

3


pattern links.

Journey Length

Target:

1500-3000 words


Each journey should feel like a story.

Story Generation Rules

Every major concept should have at least:

3 Stories


Example:

Confidence
Confidence Is Not Truth

The Strongly Supported Mistake

Growing Confidence Over Time


Example:

Perspective
The Architect And The Operator

The Executive And The Researcher

The Same Facts Different Conclusions

Patterns Domain

Patterns describe recurring structures.

Examples:

Consensus

Polarisation

Confidence Collapse

Knowledge Drift

Competing Narratives

Emergent Understanding

Signal Amplification

Evidence Cascading

Perspective Shift

Pattern Structure

Each pattern requires:

Description

Visual Shape

Indicators

Examples

Associated Concepts

Common Mistakes

Content Expansion Rules

When GitHub Copilot discovers:

New concepts


it should:

Create lexicon entry.
Link related concepts.
Create diagrams.
Identify impacted journeys.
Identify impacted patterns.
Update navigation.

Never create isolated pages.

Diagram Generation Rules

Every concept must have:

Concept Diagram


Every journey must have:

Journey Diagram


Every pattern must have:

Topology Diagram

Documentation Density Targets

Per release:

Type	MinimumFoundation Concepts	20
Lexicon Entries	25
User Journeys	10
Stories	30
Patterns	20
Topologies	10
Success Criterion

The website is considered successful when a visitor can answer:

What is Lattice?

Why does it exist?

What does it model?

How does understanding evolve?

How would I use it?

How would my organisation use it?

How would my AI systems use it?


without reading implementation documentation.

Final Copilot Instruction

When generating content:

Prefer Explanation
    over Reference

Prefer Concepts
    over Features

Prefer Understanding
    over Implementation

Prefer Examples
    over Definitions

Prefer Relationships
    over Isolation


The goal of the Lattice website is not to document software.

The goal is to teach people how to think about understanding.


# Appendix A
Documentation Templates
A.1 Foundation Concept Template
---
title:
category: foundation
status:
audience: everyone
---

# Concept Name

## Executive Summary

One paragraph explanation.

## Why This Exists

What problem does this solve?

## The Core Idea

Explain the concept.

## Example

Concrete illustration.

## What This Is Not

Explicit non-goals.

## Related Concepts

- Concept A
- Concept B
- Concept C

## Common Misunderstandings

Frequent mistakes.

## Diagram

Concept diagram.

## Learn More

Linked pages.

A.2 Lexicon Template
---
title:
category: lexicon
concept:
---

# Term

## Definition

Single clear definition.

## Why It Matters

Importance.

## Relationship To Lattice

How it contributes to understanding.

## Human Example

Real world example.

## Organisational Example

Larger scale example.

## Related Concepts

- Concept A
- Concept B
- Concept C

## Opposing Concepts

If applicable.

## Diagram

Concept structure.

## See Also

Cross references.

A.3 Audience Journey Template
---
title:
category: journey
audience:
---

# Journey Name

## Audience

Who this journey is for.

## Initial Situation

Current state.

## Problem

Barrier faced.

## Discovery

How the audience encounters Lattice.

## Adoption

First successful use.

## Expansion

How usage grows.

## Outcomes

Benefits achieved.

## Relevant Concepts

Links.

## Relevant Patterns

Links.

## Related Journeys

Links.

A.4 Pattern Template
---
title:
category: pattern
---

# Pattern Name

## Description

What the pattern is.

## Topology

Visual shape description.

## Indicators

How it can be recognised.

## Examples

Practical cases.

## Common Causes

Origins.

## Common Mistakes

Misinterpretations.

## Related Concepts

Links.

## Related Patterns

Links.

## Diagram

Topology visualisation.

A.5 Story Template
---
title:
category: story
---

# Story Name

## Scenario

The setup.

## Participants

The actors involved.

## Conflict

The tension.

## Understanding Evolution

How understanding changes.

## Resolution

Outcome.

## Concepts Demonstrated

List.

## Pattern References

List.

## Lessons

Key insights.

A.6 API Documentation Template
---
title:
category: api
---

# Endpoint Name

## Purpose

What it does.

## Request

Example.

## Response

Example.

## Concepts

What concepts this endpoint exposes.

## Permissions

Required permissions.

## Example Usage

CLI + REST examples.

## Related Documentation

Links.

# Appendix B
Validation Checklists
B.1 Foundation Page Checklist

A Foundation page is valid only if:

□ Explains why the concept exists
□ Explains the concept
□ Contains an example
□ Contains a non-goal
□ Links to 3+ concepts
□ Includes a diagram
□ Avoids implementation detail

B.2 Lexicon Entry Checklist

A Lexicon entry is valid only if:

□ Definition present
□ Human example present
□ Organisational example present
□ Why it matters section present
□ Diagram present
□ 3+ concept links
□ No circular definition
□ Explains what the term is not

B.3 Journey Checklist

A Journey is valid only if:

□ Audience identified
□ Problem identified
□ Discovery stage present
□ Adoption stage present
□ Maturity stage present
□ Outcome defined
□ 5+ concepts referenced
□ 3+ patterns referenced
□ Includes journey diagram

B.4 Pattern Checklist

A Pattern is valid only if:

□ Topology described
□ Indicators listed
□ Examples provided
□ Causes described
□ Related concepts linked
□ Related patterns linked
□ Diagram included

B.5 Story Checklist

A Story is valid only if:

□ Contains tension
□ Shows evolution of understanding
□ References concepts
□ References patterns
□ Demonstrates a lesson
□ Is not merely a feature walkthrough

B.6 API Page Checklist

A Reference page is valid only if:

□ Purpose documented
□ Request documented
□ Response documented
□ Permission documented
□ Example documented
□ Linked back to concepts


API documentation without conceptual linkage is incomplete.

# Appendix C
Site-Wide Quality Gates
C.1 Semantic Connectivity Gate

Every document must link to:

Minimum:
    3 concepts


No isolated pages permitted.

C.2 Diagram Gate

Every document must contain:

Concept Diagram

or

Journey Diagram

or

Topology Diagram


No diagramless content.

C.3 Example Gate

Every major page must include:

At least one practical example.

C.4 Audience Gate

Every page must specify:

audience:

C.5 Relationship Gate

Every page must answer:

How does this relate
to the rest of Lattice?


Explicitly.

C.6 Non-Goal Gate

Every major concept page must include:

What This Is Not


to reduce semantic drift.

C.7 Understanding Gate

Every page must favour:

Understanding


over:

Implementation


Implementation should be linked, not lead.

# Appendix D
Copilot Validation Prompt

Before generating content GitHub Copilot should evaluate:

Does this page teach understanding?

Does this page connect to other concepts?

Does this page contain examples?

Does this page reveal relationships?

Does this page help a user think differently?

Does this page explain why before how?

Does this page strengthen the overall
knowledge topology of the site?


If any answer is:

No


the page requires revision.

Final Validation Rule

A page should never exist merely because a feature exists.

A page should exist because it contributes to understanding.

Feature
    != Documentation

Concept
    -> Documentation

Relationship
    -> Documentation

Understanding
    -> Documentation


This is the key behavioural rule GitHub Copilot should follow when evolving the Lattice website over time.


The next document should absolutely be something like:

```text
LATTICE-WEB-GRAPH-01
Content Graph & Documentation Evolution Specification


which defines how concepts, stories, journeys, patterns, APIs, examples and audiences relate to each other and how updates propagate through the graph when one concept changes. That's really the missing piece that turns the site from a hierarchy of pages into a living knowledge topology.