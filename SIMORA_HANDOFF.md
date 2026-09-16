# SIMORA — PROJECT HANDOFF

> This document is the canonical handoff context for continuing the Simora project in another ChatGPT account/session.
>
> **Important:** Do not redesign the project from scratch unless explicitly requested. Treat the decisions in this document as the current source of truth, while recognizing that the actual repository may contain implementation details that must be inspected before modifying code.

---

# 1. Project Identity

## Name

**Simora**

Previous/internal name:

* Finance-OS
* user-service was originally developed as a separate identity/user-oriented component
* the project was later renamed/pivoted to **Simora**

GitHub repository:

```text
mhmdjvdsbrn/simora
```

The project is intended to become both:

1. a serious portfolio project demonstrating backend/system-design/AI engineering skills
2. a potentially real product/business

The final product should NOT feel like "just a Telegram bot".

The intended positioning is:

> **Simora is a Telegram-first business simulation and decision-support platform.**

Telegram is one interface/channel, not the domain itself.

---

# 2. Main Product Vision

Simora helps a business owner model their business, provide business data, run simulations, and use AI to understand possible decisions.

The user should eventually be able to ask things such as:

* What happens if I increase my price?
* What happens if I give a 10% discount?
* What happens if I increase my marketing budget?
* What happens if my costs increase?
* Should I launch a new product?
* What might demand look like?
* Which scenario is more profitable?
* Why did the simulation produce this result?
* What should I change?

The core principle is:

> **AI interprets, orchestrates and explains. Deterministic Go code calculates the actual business numbers.**

Gemini must not become the source of truth for mathematical calculations.

---

# 3. Product Interfaces

Simora should have ONE application frontend that works in multiple environments.

## 3.1 Telegram Bot

The Telegram Bot is primarily for:

* onboarding
* quick interactions
* notifications
* conversational AI
* shortcuts
* opening the Web App
* simple status/results

The bot should NOT become a huge text-based UI.

Complex operations should move to the Web App.

---

# 3.2 Telegram Mini App / Web App

The main application UX should be available as a Telegram Mini App.

Examples:

* business setup
* product management
* revenue/cost management
* dashboards
* charts
* simulation creation
* scenario comparison
* AI result visualization

The user should be able to click something like:

```text
[ Open Simora ]
```

from Telegram and get the full application experience.

---

# 3.3 Standalone Web App

The same frontend must also work outside Telegram.

Example:

```text
app.simora.ir
```

The application should not depend fundamentally on Telegram.

---

# 3.4 PWA

The standalone Web App should be installable as a PWA.

Therefore the final frontend architecture is:

```text
                  Simora Web App
                       |
        +--------------+--------------+
        |                             |
 Telegram Mini App              Browser / PWA
        |                             |
        +--------------+--------------+
                       |
                 Same frontend
                       |
                  Same backend
```

Do NOT create separate frontend applications for Telegram and web.

Use one frontend with a Telegram integration/adapter layer.

---

# 4. UX Philosophy

The most important UX decision:

> **Telegram is excellent for communication; Web App is better for serious interaction.**

Avoid forcing users to enter complex business data through a chatbot conversation.

Bad UX:

```text
What is your product price?
85000

How many units?
320

What is your cost?
55000

Marketing budget?
12000000
```

Better:

```text
Business
  ↓
Products
  ↓
Product form/table
  ↓
Simulation Builder
  ↓
Review
  ↓
Run Simulation
  ↓
Results
```

The Web App should provide:

* forms
* tables
* charts
* cards
* multi-step workflows
* scenario builders
* analytics
* comparison views

---

# 5. Final Product Modules

The final product should contain approximately these areas:

```text
Dashboard
Business
Products
Customers
Revenue
Costs
Marketing
Metrics
Simulations
Scenario Comparison
AI Assistant
Notifications
Settings
```

---

# 6. Dashboard

The dashboard should eventually show useful business-level information such as:

* Revenue
* Costs
* Profit
* Customers
* CAC
* LTV
* Churn
* Growth Rate
* Conversion Rate
* Marketing performance
* recent simulations
* AI recommendations

The exact visual design can evolve, but the dashboard should be data-driven rather than decorative.

---

# 7. Business Modeling

Phase 2 originally focused on Business Modeling.

The Business Service should eventually own the business's computable data.

Potential entities include:

* Business/Tenant
* Business Profile
* Business Type
* Product
* Customer
* Revenue
* Cost
* Marketing Campaign
* Pricing
* Historical observations
* Seasonality-related observations
* business metrics inputs

The exact schema should be designed incrementally after inspecting the current repository.

---

# 8. Business Types

The currently desired high-level business types are:

```text
1. Retail
2. Food & Beverage
3. Education
4. Healthcare
5. Other
```

Important historical decisions:

* E-commerce was removed because it overlaps with Retail.
* SaaS was removed.
* Clothing was removed.
* old Finance/Insurance-specific categories were removed.
* Business subtypes may be added later.

Example:

```text
Food & Beverage
    ├── Restaurant
    ├── Cafe
    ├── Fast Food
    └── Other
```

The high-level type should remain simple.

---

# 9. Important Business Data Principle

A major product principle established during the project:

> Only ask users for data that can actually contribute to computation, modeling, simulation, or decision-making.

Do not create giant questionnaires just because the AI could theoretically use the information.

The onboarding should be lightweight.

Initial onboarding should collect only the minimum information needed.

For Telegram onboarding, the desired initial information was approximately:

```text
tenant_name
business_type
```

Additional business information belongs in the Business Web App rather than an enormous Telegram conversation.

---

# 10. Multi-Tenancy

Simora is multi-tenant.

The fundamental relationship is:

```text
User
  ↓
Tenant / Business
```

For the Telegram onboarding design:

> One Telegram user ↔ one tenant

At least for the current product design.

This can evolve later if the product needs multiple businesses per user, but do not introduce that complexity without a real requirement.

---

# 11. User Service

The User Service owns identity/authentication-related concerns.

Current conceptual responsibilities:

```text
User
Identity
Tenant
Role
Permission
API Key
Authentication
Session/Refresh
```

The existing project has structures around:

```text
adapter/
    broker/
    postgresql/
    redis/

application/
    apikey/
    getme/
    login/
    refresh/
    register/
    telegram/
        getme/
        identity/

cmd/
    scheduler/
    server/

delivery/
    event/
        consumer/
        handler/
        publisher/
    grpc/
        server/

repository/
    psql/
        apikey/
        migrations/
        permission/
        role/
        rolepermission/
        tenant/
        ...
```

This is historical/current repository context and should be inspected before modifying.

---

# 12. Authentication Principles

There are TWO distinct authentication concepts.

## 12.1 User Authentication

Used for user-facing application access.

Examples:

* login
* JWT/session
* frontend authentication

---

## 12.2 Service Authentication

Used for service-to-service communication.

The project uses a service API key concept such as:

```text
x-service-api-key
```

This is used for trusted internal clients such as:

* Telegram gateway
* panel/frontend-related trusted paths where appropriate
* simulation/internal services

Important:

> Do NOT use a user's JWT as a replacement for service authentication.

A service calling another service should authenticate as a service.

---

# 13. Telegram Authentication

Earlier, Telegram persistence was found to contain serialized data including an access token/JWT.

This was explicitly considered undesirable.

Decision:

> Telegram persistence should NOT store the application's JWT/access token.

Telegram already provides a Telegram user identity.

The Telegram integration should identify the Telegram user and ask the User Service for the corresponding application identity.

Earlier design:

```text
Telegram user_id
       ↓
User Service
       ↓
get/create identity
       ↓
User/Tenant
```

Do not store a JWT in Telegram's persistent conversation state.

---

# 14. Telegram Webhook

A Telegram webhook can be used.

There was a question about webhook middleware and whether Telegram sends an authentication header.

Important distinction:

> Telegram's webhook request itself is not the application's user JWT authentication.

Telegram provides update data and can also use webhook secret validation mechanisms.

The application should validate Telegram webhook requests appropriately, while application/service authentication remains a separate concern.

---

# 15. Telegram Bot Architecture

The bot should be an adapter.

It should handle:

* Telegram Update parsing
* command routing
* Telegram user identity
* onboarding
* opening Mini App
* notifications
* simple conversational interactions

It should NOT own:

* business rules
* simulation formulas
* database business logic
* Gemini-specific domain decisions

---

# 16. Business Service

Business Service owns business data.

Likely responsibilities:

```text
Business Profile
Products
Customers
Revenue
Costs
Marketing
Pricing
Historical Business Data
Metrics Inputs
```

It should not know about:

* Telegram UI
* Telegram handlers
* Gemini prompts
* frontend components

It exposes application-level APIs/contracts.

---

# 17. Simulation Service

Simulation Service owns simulations.

Potential simulation categories already discussed:

```text
Change Price
Discount
Marketing Budget
Cost Change
New Product
Demand Forecast
```

The flow should be:

```text
Simulation Type
      ↓
Task / Scenario
      ↓
Business Data
      ↓
Deterministic Simulation Engine
      ↓
Simulation Result
      ↓
Gemini explanation/recommendation
```

Gemini should not perform the core mathematical simulation itself.

---

# 18. Business Metrics

Metrics discussed for Simora include:

```text
CAC
LTV
Churn
Elasticity
Seasonality
Growth Rate
Conversion Rate
Marketing Response
```

These should be implemented carefully.

Do not invent formulas casually.

Each metric should eventually have:

* definition
* required inputs
* formula
* assumptions
* limitations
* implementation
* tests

---

# 19. Simulation Engine

The Simulation Engine should be deterministic.

For the same:

```text
business snapshot
+
scenario parameters
+
engine version
```

it should produce the same result.

Conceptually:

```text
Input
  ↓
Validation
  ↓
Business Snapshot
  ↓
Simulation Model
  ↓
Deterministic Calculation
  ↓
Metrics
  ↓
Result
```

AI may then explain the result.

---

# 20. Why Deterministic + AI

This is one of the most important architectural decisions.

Bad architecture:

```text
User
 ↓
Gemini
 ↓
"Profit will increase 13.7%"
```

Preferred:

```text
User
 ↓
Gemini
 ↓
Structured Scenario
 ↓
Simulation Engine
 ↓
Profit = exact deterministic result
 ↓
Gemini
 ↓
Human-friendly explanation
```

Therefore:

> Gemini interprets and explains; Go calculates.

---

# 21. AI Architecture

The target AI stack is:

```text
Gemini
+
Google ADK
+
MCP
```

The AI system should eventually contain:

```text
Agents
Workflows
Tools
MCP Servers/Tools
Structured outputs
Validation
```

---

# 22. AI Flow

Target architecture:

```text
User
  ↓
AI Agent
  ↓
Intent / structured task
  ↓
Tool selection
  ↓
MCP / application tool
  ↓
Business or Simulation Service
  ↓
Deterministic result
  ↓
AI explanation
  ↓
User
```

AI should not bypass service boundaries and directly access PostgreSQL.

---

# 23. Gemini #1 / Gemini #2 Concept

An earlier desired flow discussed two conceptual AI stages:

### Gemini #1

Interpret the user's request and determine:

* simulation type
* required data
* assumptions
* structured scenario
* analysis requirements

Then:

```text
Gemini #1
    ↓
structured scenario
    ↓
Go deterministic engine
```

### Gemini #2

Take deterministic results and generate:

* explanation
* interpretation
* recommendations
* warnings
* user-friendly response

This minimizes unnecessary AI calls and keeps calculations trustworthy.

The final ADK implementation can refine this architecture, but the core separation should remain.

---

# 24. ADK

ADK should be used for agent/workflow orchestration rather than putting random Gemini calls throughout services.

Potential structure:

```text
ai/
├── agent/
├── workflows/
├── tools/
└── mcp/
```

The AI layer should have clear boundaries.

Business Service should not import the Gemini SDK just to answer a user.

---

# 25. MCP

MCP is intended as the AI-to-system tool boundary.

Potential MCP tools:

```text
get_business_profile
get_products
get_revenue
get_costs
get_marketing_data
calculate_metrics
create_simulation
run_simulation
get_simulation_result
compare_simulations
```

The exact tool list should be finalized while implementing.

MCP tools should invoke application/service contracts.

They should NOT directly query arbitrary database tables.

---

# 26. Frontend Technology Direction

The planned frontend stack is:

```text
Next.js
TypeScript
PWA
Telegram Mini App integration
```

Tailwind is an acceptable/default styling choice unless another explicit decision is made.

The frontend should be one application.

---

# 27. Frontend Architecture

Conceptually:

```text
apps/web/

UI
 ↓
Application features
 ↓
API client / frontend SDK
 ↓
Backend
```

Telegram-specific code should live behind an adapter.

For example:

```text
platform/
    telegram/
    browser/
```

The business components should not contain things like:

```text
window.Telegram.WebApp...
```

everywhere.

Instead:

```text
platform.open()
platform.close()
platform.haptic()
platform.getUser()
```

or equivalent abstraction.

---

# 28. PWA Requirements

The Web App should eventually support:

* installability
* manifest
* service worker
* responsive layout
* mobile-first behavior
* standalone mode
* browser authentication

The PWA and Telegram Mini App should share the same application UI.

---

# 29. Telegram Mini App Requirements

The Mini App should eventually use Telegram capabilities where helpful:

* init data
* user identity
* theme
* MainButton
* BackButton
* haptic feedback
* Telegram viewport behavior

But these are enhancements.

The application should remain functional outside Telegram.

---

# 30. Main User Journey

A representative final user journey:

```text
Telegram Bot
    ↓
/start
    ↓
Identity / Onboarding
    ↓
Business created
    ↓
Open Simora
    ↓
Dashboard
    ↓
Business
    ↓
Products / Revenue / Costs / Marketing
    ↓
Simulation
    ↓
Choose simulation type
    ↓
Configure scenario
    ↓
Review
    ↓
Run
    ↓
Deterministic Engine
    ↓
Results
    ↓
Gemini explanation
    ↓
Recommendation
```

---

# 31. Example Simulation UX

Example:

```text
Create Simulation

What do you want to change?

○ Price
○ Discount
○ Marketing Budget
○ Cost
○ New Product
○ Demand Forecast

                    Continue →
```

Then:

```text
Price Simulation

Product
[ Product A ▼ ]

Current Price
[ 85,000 ]

New Price
[ 95,000 ]

Marketing Budget
[ 12,000,000 ]

                    Run Simulation
```

Then:

```text
Simulation Result

Revenue      +12.4%
Profit        +8.7%
Demand        -4.1%

[ Chart ]

AI Analysis

The price increase appears profitable
under the current demand assumptions.

[ Compare Scenarios ]
```

This is a UX example, not a final hardcoded design.

---

# 32. Infrastructure

The project has been using / planning:

```text
PostgreSQL
Redis
NATS
Traefik
Docker Compose
```

The preference is:

> Docker Compose over Docker Swarm.

---

# 33. Database Architecture

The intended architecture is service-owned databases.

Historically:

```text
user-db
business-db
```

were already being used/planned.

Simulation should eventually have its own storage if the service requires persistence.

Example:

```text
user-db
business-db
simulation-db
```

Do not create cross-service foreign-key coupling.

Services communicate through APIs/events.

---

# 34. PostgreSQL

PostgreSQL is the primary system of record.

Each service should own its migrations.

Do not use a shared database schema merely for convenience.

---

# 35. Redis

Redis can be used for:

* cache
* ephemeral state
* rate limiting
* sessions where appropriate
* background coordination

Do not use Redis as the primary business database.

---

# 36. NATS

NATS is intended for event-driven communication.

Potential events:

```text
user.created
tenant.created
business.updated
product.updated
simulation.created
simulation.completed
notification.requested
```

The event architecture should be introduced where it provides actual value.

Do not add event-driven complexity just for the sake of microservices.

---

# 37. Traefik

Traefik is intended as the gateway/reverse proxy.

Potential routing:

```text
app.simora.ir
api.simora.ir
```

and internal service routing where needed.

---

# 38. Go Architecture Preferences

The backend is primarily Go.

The project prefers clear, incremental architecture rather than excessive abstraction.

A useful conceptual dependency direction:

```text
delivery
   ↓
application
   ↓
domain
   ↓
ports/interfaces

infrastructure → ports
```

Domain should not depend on:

* PostgreSQL driver
* Redis client
* NATS client
* Telegram SDK
* Gemini SDK
* HTTP framework

---

# 39. Rich Error Philosophy

Avoid duplicating rich-error definitions everywhere.

Repositories should not return use-case-specific rich errors.

Repositories should expose infrastructure/domain-relevant errors.

The application layer should translate errors into use-case semantics.

Keep error handling simple and consistent.

---

# 40. API / gRPC

The existing project uses gRPC for internal/user-service communication.

The final architecture can use:

* HTTP for frontend-facing APIs where appropriate
* gRPC for internal service communication
* events via NATS for asynchronous workflows

Do not force everything into one protocol.

Use the protocol appropriate to the boundary.

---

# 41. Proto / Contract Philosophy

Contracts should be explicit.

If gRPC is used:

```text
proto/
```

should be treated as a first-class contract.

Changing contracts should be incremental.

Do not make unrelated contract changes in one PR.

---

# 42. Git / Development Philosophy

The user prefers incremental PRs/commits.

Important rule:

> Avoid giant changes that mix unrelated architectural decisions.

Before implementing a large change:

1. inspect existing code
2. identify affected boundaries
3. propose change
4. validate architecture
5. implement
6. test
7. review diff
8. continue

---

# 43. Audit Before Code

The user explicitly prefers:

> Audit first, then code.

When working on an existing part of the project:

* inspect current implementation
* identify architectural problems
* distinguish actual bugs from preferences
* propose minimal changes
* wait for approval when a change is significant

Do not blindly rewrite working code.

---

# 44. Migration Philosophy

There was an explicit discussion about whether to:

* overwrite old migrations
* or create new migrations for changes

Preferred production-safe principle:

> Once migrations have been applied/shared, do not rewrite history casually. Create forward migrations.

For a disposable development database, migrations can be squashed/reset if explicitly desired.

---

# 45. Telegram Persistence

Telegram persistence was previously inspected and found to contain serialized state including:

```text
access_token
```

This led to the decision to remove JWT persistence from Telegram state.

Do not reintroduce application JWTs into Telegram persistence.

---

# 46. Current Telegram Identity Model

The desired flow is:

```text
Telegram update
      ↓
Telegram user_id
      ↓
User Service
      ↓
Get/Create Telegram Identity
      ↓
Application User
      ↓
Tenant
```

The Telegram gateway should not access the User Service repository directly.

It should call the User Service through its application/API boundary.

---

# 47. Initial Telegram Onboarding

The desired initial onboarding is intentionally small.

If no user/tenant exists:

```text
What is your business name?

[ ... ]

What type of business is it?

[ Retail ]
[ Food & Beverage ]
[ Education ]
[ Healthcare ]
[ Other ]
```

Then the system creates the required identity/tenant.

Do not ask for every business metric during onboarding.

---

# 48. Service API Keys

Service-to-service authentication uses API keys.

Conceptually:

```text
x-service-api-key: ...
```

API keys are persisted/managed by the User Service or appropriate auth subsystem.

Do not hardcode them in source.

Use environment/configuration.

---

# 49. Configuration

Configuration should be environment-based.

Example:

```env
APP_ENV=development

USER_DB_URL=
BUSINESS_DB_URL=
SIMULATION_DB_URL=

REDIS_URL=
NATS_URL=

TELEGRAM_BOT_TOKEN=
TELEGRAM_WEBAPP_URL=

GEMINI_API_KEY=
```

Never commit real secrets.

---

# 50. Current Repository Direction

The historical repository root was a single Go monorepo with one `go.mod`.

The existing project had a user-service structure and infrastructure around:

```text
user-db
business-db
redis
traefik
```

The final architecture may evolve the repository structure, but migration from the existing code should be deliberate.

A possible final structure:

```text
simora/
├── apps/
│   ├── web/
│   └── telegram-bot/
│
├── services/
│   ├── user/
│   ├── business/
│   └── simulation/
│
├── ai/
│   ├── agent/
│   ├── workflows/
│   ├── tools/
│   └── mcp/
│
├── packages/
│   ├── contracts/
│   └── frontend-sdk/
│
├── deploy/
│   ├── docker/
│   └── traefik/
│
├── docs/
├── scripts/
├── docker-compose.yml
├── Makefile
└── .env.example
```

This is a target structure, not necessarily a mandate to immediately reorganize the current repository.

---

# 51. Final Incremental Roadmap

The intended development order is:

## Increment 00 — Final Architecture

Define:

* service boundaries
* repository structure
* database ownership
* communication
* authentication
* frontend strategy
* AI architecture

---

## Increment 01 — Contracts + Foundation

Implement:

* shared configuration
* contracts
* base infrastructure
* Docker foundation
* service skeletons

---

## Increment 02 — User Service

Complete:

* users
* tenants
* Telegram identity
* auth
* service API keys
* roles/permissions
* session/auth flow

---

## Increment 03 — Business Service

Implement:

* business profile
* business type
* products
* revenue
* costs
* customers
* marketing
* business observations
* required metrics data

---

## Increment 04 — Simulation Engine

Implement deterministic models:

* price change
* discount
* marketing budget
* cost change
* new product
* demand forecast

Also:

* simulation persistence
* scenario comparison
* metric calculations
* tests

---

## Increment 05 — Gemini + ADK

Implement:

* agents
* workflows
* structured outputs
* intent interpretation
* scenario planning
* result explanation

Keep deterministic calculation outside Gemini.

---

## Increment 06 — MCP

Implement tools for:

* business lookup
* products
* metrics
* simulation
* comparison
* result retrieval

Use application-level boundaries.

---

## Increment 07 — Telegram

Implement:

* bot
* onboarding
* commands
* notifications
* Mini App launch
* AI conversation

---

## Increment 08 — Web / PWA / Mini App

Implement:

* dashboard
* business management
* product management
* revenue/cost UI
* simulation builder
* results
* charts
* AI assistant
* settings
* responsive mobile UI
* PWA
* Telegram adapter

---

## Increment 09 — Integration

Test complete flows:

```text
Telegram
 → identity
 → business
 → Mini App
 → simulation
 → deterministic engine
 → AI
 → result
 → notification
```

Also:

```text
Browser/PWA
 → login
 → business
 → simulation
 → AI
```

---

## Increment 10 — Production Hardening

Add:

* validation
* error handling
* observability
* rate limiting
* security
* migrations
* backups strategy
* health checks
* metrics
* logs
* production Docker configuration
* documentation
* E2E tests

---

# 52. What NOT To Do

Do not:

1. Turn the project into a giant Telegram chatbot.
2. Store JWTs in Telegram persistence.
3. Make Gemini responsible for exact calculations.
4. Let AI directly access databases.
5. Couple Business domain to Telegram.
6. Couple Business domain to Gemini.
7. use user's JWT as service authentication.
8. create separate frontend applications for Telegram and PWA.
9. collect huge amounts of unnecessary onboarding data.
10. introduce microservice complexity without a reason.
11. rewrite migration history casually.
12. make huge unrelated commits.
13. rewrite working architecture without auditing it first.
14. add entities simply because they sound useful.
15. build a fake "AI simulation" that returns invented numbers.

---

# 53. Important Product Principle

The final product should answer this question:

> "Can a real business owner provide enough information to Simora and get a meaningful, explainable answer to a business decision?"

If a feature does not contribute to that goal, question whether it belongs in the first version.

---

# 54. Important Engineering Principle

The final system should demonstrate strong backend engineering rather than merely AI API integration.

Portfolio value should come from:

* clean architecture
* domain modeling
* multi-tenancy
* service boundaries
* deterministic simulation
* event-driven architecture
* authentication
* PostgreSQL
* Redis
* NATS
* gRPC
* Docker
* PWA/Mini App
* Gemini
* ADK
* MCP
* testing
* observability

AI should be a meaningful part of the product, not a wrapper around a single Gemini API call.

---

# 55. Current Status

Historical status:

* Phase 1 Foundation was completed.
* Multi-tenant identity architecture was established.
* Telegram onboarding was implemented/discussed.
* User service exists.
* Telegram identity flow exists.
* Service authentication/API keys were implemented/discussed.
* Telegram JWT persistence was identified and removed.
* Business DB infrastructure was introduced.
* Project moved toward Phase 2 Business Modeling.

However:

> This handoff is intended to guide the **final complete product**, not to force continuation of the old Phase 1 implementation exactly as-is.

The actual repository should be inspected before deciding what to preserve, migrate, refactor, or replace.

---

# 56. Current Final Vision

The final Simora should look conceptually like this:

```text
                         ┌──────────────────────┐
                         │      Telegram        │
                         │ Bot + Notifications  │
                         └──────────┬───────────┘
                                    │
                                    ▼
                         ┌──────────────────────┐
                         │ Telegram Mini App    │
                         └──────────┬───────────┘
                                    │
                  ┌─────────────────┴─────────────────┐
                  │                                   │
          ┌───────▼────────┐                 ┌────────▼────────┐
          │ Browser / PWA  │                 │   Web Frontend  │
          └───────┬────────┘                 └────────┬────────┘
                  │                                   │
                  └─────────────────┬─────────────────┘
                                    │
                              API / Gateway
                                    │
             ┌──────────────────────┼──────────────────────┐
             │                      │                      │
      ┌──────▼───────┐      ┌───────▼────────┐     ┌──────▼─────────┐
      │ User Service │      │Business Service│     │Simulation      │
      │              │      │                │     │Service          │
      └──────┬───────┘      └───────┬────────┘     └──────┬─────────┘
             │                      │                     │
             │                      │              Deterministic
             │                      │                 Engine
             │                      │                     │
             └──────────────────────┼─────────────────────┘
                                    │
                              Events / APIs
                                    │
                          ┌─────────▼─────────┐
                          │   AI Layer        │
                          │ Gemini + ADK      │
                          │ + MCP             │
                          └─────────┬─────────┘
                                    │
                          Explanation / Agent
                                    │
                                    ▼
                                  User
```

---

# 57. Instructions For The Next AI Assistant

When continuing this project:

## First

Read this document completely.

Then inspect the actual repository.

Do not immediately start rewriting code.

---

## Second

Create an audit containing:

```text
1. Current architecture
2. Current repository structure
3. What already exists
4. What conflicts with final architecture
5. What can be reused
6. What should be refactored
7. What is missing
8. Recommended next increment
```

---

## Third

Do not implement all increments at once.

Work incrementally.

For each increment:

```text
Audit
↓
Plan
↓
Implementation
↓
Tests
↓
Review
↓
Next increment
```

---

## Fourth

When a significant architectural choice is ambiguous, explain the tradeoff before implementing it.

The project owner prefers explicit architectural decisions over silently making large changes.

---

# 58. Definition of Done

Simora is considered complete only when:

### Backend

* services compile
* migrations work
* authentication works
* service authentication works
* APIs/contracts are documented
* business domain works
* simulation engine works
* deterministic tests exist

### AI

* Gemini integration works
* ADK workflows work
* MCP tools work
* AI uses tools rather than hallucinating business data
* deterministic results are explainable by AI

### Telegram

* onboarding works
* identity works
* Mini App opens
* notifications work
* AI interaction works

### Frontend

* responsive
* browser works
* PWA works
* Telegram Mini App works
* dashboard works
* business management works
* simulations work
* results work
* AI assistant works

### Infrastructure

* Docker Compose works
* PostgreSQL works
* Redis works
* NATS works
* gateway works
* health checks exist
* configuration is documented

### Quality

* unit tests
* integration tests
* E2E tests for critical flows
* proper errors
* logging
* observability
* documentation

---

# 59. One-Sentence Product Definition

> **Simora is a Telegram-first business decision platform where users model their business, run deterministic simulations, and use Gemini-powered agents to understand and act on the results.**

---

# 60. Final Rule

**Do not optimize for building the largest system.**

Optimize for building a system where:

```text
Business Data
      ↓
Reliable Domain Model
      ↓
Deterministic Simulation
      ↓
AI Interpretation
      ↓
Clear Decision
```

is trustworthy, understandable, testable, and pleasant to use.

That is the core of Simora.
