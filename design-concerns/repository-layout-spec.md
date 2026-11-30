# LATTICE-WEB-01
# Lattice GitHub Pages Website Specification
## Cognitive Fabric Documentation Experience

**Status:** Design Specification  
**Audience:** GitHub Copilot / Developers / Documentation Authors  
**Purpose:** Define the visual, structural, navigational and content architecture for the public Lattice website and documentation experience.

---

# 1. Design Philosophy

The Lattice website must not feel like:

- Product documentation
- API documentation
- Traditional knowledge management
- Generic graph databases
- Enterprise governance software
- AI tooling websites

The website should feel like:

```text
A map of understanding.
```

Visitors should leave with the feeling that:

> Lattice models knowledge, assertions, relationships, confidence, evidence and perspective.

---

# 2. Core Narrative

Lattice exists because knowledge is rarely singular.

People hold:

```text
Assertions
Beliefs
Evidence
Perspectives
Confidence
Contradictions
```

simultaneously.

Traditional systems force:

```text
One Answer
```

Lattice enables:

```text
Multiple Understandings
```

and provides structure for navigating them.

---

# 3. Visual Language

## Primary Theme

### Cognitive Fabric

The entire site should be built around:

```text
Living knowledge topology
```

rather than:

```text
Folders
Documents
Pages
```

Visual motifs:

- Synaptic fields
- Knowledge clusters
- Cognitive pathways
- Confidence gradients
- Perspective lenses
- Tension fields
- Assertion networks

---

# 4. Colour System

## Foundation

```css
--void-navy: #061326;
--deep-ocean: #0F2747;
```

Represents:

```text
Knowledge Space
```

---

## Assertion

```css
--assertion-cyan: #55D8FF;
```

Represents:

```text
Relationships
Known Connections
```

---

## Understanding

```css
--understanding-violet: #8B7DFF;
```

Represents:

```text
Emergence
Synthesis
```

---

## Confidence

```css
--confidence-gold: #F5C85A;
```

Represents:

```text
Highly Defended Assertions
Strong Confidence
```

---

## Cognitive Tension

```css
--tension-amber: #FF8A65;
```

Represents:

```text
Contradiction
Competing Views
Unresolved Understanding
```

---

## Text

```css
--lattice-silver: #DCE8F0;
--structural-steel: #92A8BD;
```

---

# 5. Typography

## Headings

```css
Space Grotesk
```

Characteristics:

```text
Modern
Intelligent
Architectural
```

---

## Body

```css
Inter
```

Characteristics:

```text
Readable
Professional
Natural
```

---

## Code

```css
JetBrains Mono
```

Used for:

```text
API definitions
CLI examples
YAML
JSON
Configuration
```

---

# 6. Website Structure

The website serves multiple audiences.

Do not structure around products.

Structure around questions.

---

# 7. Navigation Model

```text
Home

What Is Lattice?

For Me

For My Team

For My Organisation

What Can I Do?

Learn

Develop

Reference

Community
```

---

# 8. Landing Page

## Hero

Headline options:

### Preferred

```text
The Shape Of Understanding
```

Subheading:

```text
Explore assertions, relationships,
evidence, confidence and competing
perspectives.
```

---

## Hero Visual

Animated cognitive fabric.

Features:

- Knowledge clusters
- Confidence glow
- Contradiction regions
- Perspective layers
- Moving relationship paths

Not:

- AI brains
- Robots
- Network diagrams

---

# 9. What Is Lattice?

Purpose:

Answer:

```text
What is this?
```

Topics:

- Assertions
- Evidence
- Confidence
- Knowledge relationships
- Perspective
- Understanding
- Cognitive tension

Illustration:

```text
Assertion
    →
Evidence
        →
Confidence
            →
Understanding
```

---

# 10. For Me

Audience:

Individual users.

Questions:

```text
What do I know?

What have I learned?

What evidence supports this?

What am I missing?
```

Examples:

- Personal research
- Knowledge notes
- Learning systems
- Understanding maps

---

# 11. For My Team

Audience:

Teams.

Questions:

```text
What do we believe?

Where do we disagree?

What evidence exists?

What are we assuming?
```

Examples:

- Design reviews
- Decision records
- Project understanding
- Team knowledge

---

# 12. For My Organisation

Audience:

Leadership.

Questions:

```text
What does the organisation know?

What is disputed?

What are our assumptions?

How does understanding evolve?
```

Examples:

- Governance
- Strategy
- Risk
- Architecture
- Institutional memory

---

# 13. What Can I Do With Lattice?

Purpose:

Inspiration section.

Title:

```text
Explore Possibilities
```

Examples:

### Research Mapping

Map competing theories.

### Architecture Reasoning

Track technical decisions.

### Risk Understanding

Model disagreement and confidence.

### Product Knowledge

Connect evidence to outcomes.

### Knowledge Archaeology

Discover how understanding evolved.

### AI Memory

Provide durable knowledge for AI systems.

---

# 14. Learn

Conceptual documentation.

Topics:

```text
Assertions

Evidence

Confidence

Perspectives

Relationships

Tension

Engrams

Knowledge Clusters

Knowledge Topologies
```

---

# 15. Develop

Audience:

Builders.

Structure:

## Getting Started

Installation.

## Build

Compile and run.

## Configuration

Core configuration.

## Concepts

Developer mental model.

## Integration

Embedding Lattice.

## Deployment

Production deployment.

---

# 16. API Reference

Generated directly from code.

Structure:

```text
REST API

CLI

SDK

Schema

Events

Webhooks
```

Auto-generation strongly preferred.

---

# 17. Documentation Content Style

Content should be:

```text
Curious
Thoughtful
Explanatory
```

Not:

```text
Marketing
Corporate
Sales Focused
```

Every page should answer:

```text
Why does this matter?
```

before:

```text
How does it work?
```

---

# 18. Knowledge Visualisations

Reusable components.

## Assertion Card

Displays:

```text
Claim
Evidence
Confidence
```

---

## Perspective Lens

Shows:

```text
Architect View

Operator View

Research View

Leadership View
```

against the same knowledge base.

---

## Tension Indicator

Shows:

```text
Agreement

Weak Conflict

Strong Conflict
```

without treating conflict as error.

---

## Confidence Spectrum

Visual scale:

```text
Low Confidence
        →
High Confidence
```

using brightness and colour.

---

# 19. Animation Principles

Allow:

- Subtle node motion
- Synaptic glow
- Relationship flow
- Cluster emergence

Avoid:

- Flashiness
- Heavy motion
- Constant movement

The experience should feel:

```text
Alive
```

rather than:

```text
Animated
```

---

# 20. Page Generation Rules

GitHub Copilot should:

1. Discover documentation automatically.
2. Group documentation into audience-based journeys.
3. Generate navigation from concepts first.
4. Surface examples prominently.
5. Generate API documentation automatically.
6. Preserve visual language consistently.
7. Prefer diagrams over large text blocks.
8. Use the confidence / evidence / perspective vocabulary throughout.

---

# 21. Design Goal

When a visitor leaves the site they should think:

> Lattice is a system for understanding understanding.

Not:

> Lattice is another database.

Not:

> Lattice is another AI framework.

Not:

> Lattice is another graph technology.

The site should communicate that Lattice helps people and organisations navigate:

```text
Knowledge
Relationships
Perspectives
Confidence
Contradictions
Evidence
```

and understand how understanding itself evolves over time.