# Simora

> An AI-powered business simulation platform built on top of a scalable multi-tenant backend architecture.

Simora is a platform that helps businesses understand possible outcomes of their decisions by combining:

* Business data modeling
* Scenario generation
* Simulation engines
* AI agents
* Decision support workflows

The system is designed around a service-oriented architecture where AI capabilities are separated from core business logic and simulation models.

---

# Overview

Business decisions often involve uncertainty:

* What happens if we increase prices?
* How will customer demand change?
* What if we increase marketing budget?
* How will hiring affect operational costs?
* What strategy maximizes profit?

Simora provides a framework to model these decisions, simulate possible outcomes, and help users make data-driven decisions.

The platform separates:

```
AI Reasoning
      |
      |
Simulation Engine
      |
      |
Business Domain Models
      |
      |
Business Data
```

AI understands the user's intent and creates scenarios, while deterministic simulation services calculate possible outcomes.

---

# Architecture

```
                         Users
                           |
                           |
                      Telegram Bot
                           |
                           |
                         AI Agent
                    (ADK + Gemini + MCP)
                           |
                           |
                    Scenario Generation
                           |
                           |
        -----------------------------------------
        |                                       |
        v                                       v

 Business Service                    Simulation Service
        |                                       |
        |                                       |
        v                                       v

 Business Data Models              Simulation Models

        |
        |
        v

 User / Tenant Platform
```

---

# Core Services

## User Service

The foundation service responsible for identity and access management.

Responsibilities:

* User management
* Tenant management
* Authentication
* Authorization
* Role management
* API key management
* Identity resolution

The User Service is designed as a reusable identity layer for the entire platform.

---

## Business Service

Responsible for managing business-related information.

Examples:

* Company profile
* Products
* Revenue
* Costs
* Customers
* Marketing information
* Operational data

The Business Service provides structured data for AI agents and simulation models.

---

## Simulation Service

The Simulation Service is responsible for deterministic scenario execution.

It does not make decisions using AI.

Instead, it calculates possible outcomes using business models.

Examples:

Input:

```
Increase product price by 5%
```

Simulation:

```
Demand Model
     |
     v
Revenue Model
     |
     v
Cost Model
     |
     v
Profit Model
```

Output:

```
Scenario:
+5% Price

Expected Result:

Revenue: +4.2%
Customers: -1.8%
Profit: +2.7%
```

---

## AI Service

The AI layer acts as the decision assistant.

Responsibilities:

* Understand user requests
* Extract business objectives
* Generate simulation scenarios
* Select required tools
* Communicate with backend services through MCP

The AI service does not own business logic.

Example:

User:

```
I want to increase my product prices.
What is the best strategy?
```

AI:

```
Creates scenarios:

Scenario 1:
+2% price increase

Scenario 2:
+5% price increase

Scenario 3:
+8% price increase
```

Then sends them to Simulation Service.

---

## Telegram Service

Telegram is the first user interface.

Responsibilities:

* User onboarding
* Authentication through Telegram identity
* Conversation handling
* Communication with AI Service

Flow:

```
Telegram User

      |

Telegram Service

      |

User Service

      |

Tenant Created
```

---

# Multi-Tenant Architecture

Simora is designed as a multi-tenant platform.

Each organization has isolated:

* Users
* Business data
* Simulations
* AI context

Example:

```
Tenant A
 |
 |-- Users
 |-- Products
 |-- Business Data
 |-- Simulations


Tenant B
 |
 |-- Users
 |-- Products
 |-- Business Data
 |-- Simulations
```

---

# Repository Structure

```
simora/

├── internal/
│
│   ├── user/
│   │
│   ├── panel/
│   │
│   ├── business/
│   │
│   └── simulation/
│
├── ai/
│
├── telegram/
│
├── contract/
│   └── proto/
│
├── scripts/
│
├── env/
│
├── deployment/
│
├── pkg/
│
├── docker-compose.yml
│
└── README.md
```

---

# Technology Stack

## Backend

* Go
* gRPC
* Protocol Buffers
* Echo Framework
* PostgreSQL
* JWT Authentication

## AI Platform

* Python
* Google Gemini
* Google ADK
* MCP

## Infrastructure

* Docker
* Docker Compose
* Linux
* CI/CD Ready Architecture

---

# Design Principles

## Separation of Concerns

AI, simulation, and business logic are independent components.

```
AI
 |
 | understands intent

Simulation
 |
 | calculates outcomes

Business
 |
 | owns domain data
```

---

## AI is not the source of truth

AI generates decisions and scenarios.

Business rules and calculations remain deterministic and testable.

---

## Service Boundaries

Each service owns its responsibility:

```
User Service
    |
    | identity

Business Service
    |
    | business knowledge

Simulation Service
    |
    | mathematical models

AI Service
    |
    | reasoning layer
```

---

# Development Roadmap

## Phase 1 — Foundation

* Multi-tenant identity system
* Telegram onboarding
* Service communication
* Core architecture

## Phase 2 — Business Modeling

* Business profiles
* Products
* Revenue models
* Cost models

## Phase 3 — Simulation Engine

* Pricing simulation
* Demand modeling
* Profit simulation
* Marketing scenarios

## Phase 4 — AI Agent

* Gemini integration
* ADK workflows
* MCP tools
* Decision assistant

---

# Project Status

🚧 Under active development

Simora is currently focused on building the foundation for an AI-powered business decision simulation platform.
