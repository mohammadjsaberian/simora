# SIMORA --- PROJECT HANDOFF

> **Canonical architecture handoff --- Business-State Architecture**
>
> This document is the current source of truth for continuing Simora in
> another ChatGPT/Codex session. Always inspect the actual repository
> before changing code. Do not redesign the system from scratch unless
> explicitly requested.

------------------------------------------------------------------------

# 1. Project Identity

**Name:** Simora\
**Repository:** `mhmdjvdsbrn/simora`

Simora is intended to be both a serious engineering portfolio project
and a potentially real product.

> **Simora is a Telegram-first business simulation and decision-support
> platform.**

Telegram is an interface/channel, not the domain.

------------------------------------------------------------------------

# 2. Core Product Vision

Simora helps a business owner describe how their business economically
works, keep that model current over time, run deterministic simulations,
and use AI to understand decisions and results.

Representative questions:

-   What happens if I increase prices?
-   What happens if costs rise?
-   What happens if I increase marketing spend?
-   How is inflation affecting my margin?
-   Which cost driver is hurting profitability?
-   What happens if demand changes?
-   Which scenario is more profitable?
-   Why did the simulation produce this result?

Core rule:

> **AI interprets, orchestrates and explains. Deterministic Go code
> calculates source-of-truth business numbers.**

Gemini must never become the source of truth for mathematical
calculations.

------------------------------------------------------------------------

# 3. Product Interfaces

Simora has one shared application frontend.

``` text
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

The current frontend location is:

``` text
front_end/pwa/
```

Do not create a separate Telegram frontend.

## Telegram Bot

Telegram is primarily responsible for:

-   identity/onboarding entry
-   notifications
-   quick interactions
-   conversational AI
-   shortcuts
-   opening the PWA/Mini App
-   simple status/results

Telegram must not own business rules, simulation formulas, business
persistence, or large data-entry flows.

## PWA / Mini App

The PWA is the primary serious interaction surface:

-   registration/login
-   adaptive business onboarding
-   dashboard
-   business data management
-   monthly check-ins
-   offering/category management
-   revenue/cost management
-   economic context
-   future simulation
-   future AI workspace

------------------------------------------------------------------------

# 4. Current Frontend Direction

Stack:

``` text
Next.js
TypeScript
Tailwind CSS
shadcn/ui conventions
TanStack Query
React Hook Form
Zod
next-themes
next-intl
PWA
Telegram adapter
```

Requirements:

-   mobile-first
-   browser + Telegram Mini App
-   `fa-IR` and `en-US`
-   RTL/LTR
-   Vazirmatn for Persian
-   Inter for English
-   light/dark mode
-   semantic design tokens
-   premium minimal glassmorphism
-   no raw/unstyled HTML controls
-   no restaurant-specific visual identity

Desired visual character:

-   premium
-   calm
-   intelligent
-   lightweight
-   generous whitespace
-   subtle gradients
-   glass surfaces
-   rounded geometry
-   restrained motion
-   clear hover/focus/selected/disabled/error states

------------------------------------------------------------------------

# 5. Canonical User Journey

The current target journey is:

``` text
Register / Login
      ↓
Resolve Business Setup State
      ↓
Adaptive Business Onboarding
      ↓
Initial Business Snapshot
      ↓
Business Workspace / Dashboard
      ↓
Monthly Business Check-ins
      ↓
Historical Business State
      ↓
Business Snapshot
      ↓
Deterministic Simulation
      ↓
AI Interpretation
```

A newly registered browser/PWA user must not be sent directly to
Products.

If onboarding is incomplete, redirect to onboarding.

If onboarding is complete, redirect to Dashboard.

Onboarding must be resumable.

------------------------------------------------------------------------

# 6. Major Business Architecture Principle

Business Service is **not Product-centric**.

The canonical model is:

``` text
Business
   ↓
Business State Over Time
   ↓
Structured Business Data
   ↓
Business Snapshot
   ↓
Future Simulation / AI
```

A business may sell:

-   physical products
-   services
-   subscriptions
-   courses
-   treatments
-   bookings
-   packages
-   projects/contracts
-   manufacturing outputs
-   mixed offerings

Products are optional detail, not a prerequisite for using Simora.

Core product principle:

> **Collect the minimum high-value structured information required to
> understand how the business economically works.**

Do not force a business with hundreds or thousands of SKUs to manually
enter every product.

------------------------------------------------------------------------

# 7. Business Service Ownership

Business Service owns computable business state.

Target responsibilities:

``` text
Business
├── Profile
├── Business Type
├── Business Subtype
├── Business Model
├── Capabilities / Drivers
│
├── Offering Groups / Categories
├── Individual Offerings / Products [optional]
│
├── Customers / Customer Segments
├── Revenue
├── Costs
├── Sales / Demand
├── Capacity
├── Marketing
├── Pricing / Price History
│
├── Economic Context
│   ├── General Inflation
│   ├── Business Cost Inflation
│   ├── Selling Price Change
│   └── Cost Driver Inflation
│
├── Questionnaire / Data Collection
├── Initial Snapshot
├── Monthly Observations
├── Data Quality / Completeness
└── Business Snapshot
```

Business Service must not know about:

-   Telegram UI
-   frontend components
-   Gemini prompts
-   ADK orchestration
-   simulation formulas

------------------------------------------------------------------------

# 8. Business Type + Subtype

Business onboarding must collect both `BusinessType` and
`BusinessSubtype`.

High-level taxonomy must be broad and extensible. Current desired
direction includes:

``` text
Retail / Commerce
Services
Manufacturing / Production
Food & Beverage
Technology / Software
Healthcare
Education
Construction
Transportation / Logistics
Hospitality
Professional Services
Agriculture
Entertainment / Media
Other
```

Subtype depends on type.

Examples:

``` text
Food & Beverage
├── Restaurant
├── Cafe
├── Bakery
├── Catering
└── Other

Retail / Commerce
├── Fashion
├── Electronics
├── Grocery
├── Beauty
├── General Retail
└── Other

Education
├── School
├── Training Center
├── Online Education
├── Private Tutor
└── Other

Healthcare
├── Clinic
├── Dental
├── Diagnostic
└── Other
```

These examples are not exhaustive.

Do not scatter type/subtype strings across frontend code. The taxonomy
must be maintainable and extensible.

------------------------------------------------------------------------

# 9. Business Model

Industry alone is not enough to understand how a business works.

Capture the business/revenue model, for example:

``` text
Physical Products
Services
Subscription
Projects / Contracts
Booking / Session
Marketplace
Mixed
Other
```

Business Type + Subtype + Business Model help resolve relevant
capabilities and questions.

------------------------------------------------------------------------

# 10. Business Capabilities / Drivers

Do not implement business behavior using hundreds of subtype-specific
`if` statements.

Use a capability/driver model.

Potential capabilities include:

``` text
USES_RAW_MATERIALS
PURCHASES_FINISHED_GOODS
USES_CONSUMABLES
CAPACITY_BASED
INVENTORY_DEPENDENT
LABOR_INTENSIVE
SUBSCRIPTION_BASED
RECURRING_REVENUE
TRANSACTION_BASED
PROJECT_BASED
BOOKING_BASED
SEASONAL
MARKETING_DEPENDENT
```

Examples:

``` text
Restaurant
→ USES_RAW_MATERIALS
→ USES_CONSUMABLES
→ CAPACITY_BASED
→ TRANSACTION_BASED

Fashion Retailer
→ PURCHASES_FINISHED_GOODS
→ INVENTORY_DEPENDENT
→ TRANSACTION_BASED

Education
→ CAPACITY_BASED
→ SERVICE_BASED

Healthcare
→ CAPACITY_BASED
→ USES_CONSUMABLES
→ SERVICE_BASED

SaaS
→ SUBSCRIPTION_BASED
→ RECURRING_REVENUE
```

The exact capability vocabulary should be implemented pragmatically and
incrementally.

------------------------------------------------------------------------

# 11. Adaptive Questionnaire Architecture

Onboarding must not be one giant hardcoded frontend form.

Canonical concept:

``` text
Questionnaire
      ↓
Sections
      ↓
Questions
      ↓
Conditions
      ↓
Answers
      ↓
Structured Business Data
```

Required modes:

``` text
ONBOARDING
MONTHLY_CHECKIN
DATA_COMPLETION
```

Question visibility may depend on:

-   Business Type
-   Business Subtype
-   Business Model
-   Capabilities
-   previous answers
-   existing data
-   missing high-value data

Do not build a generic BPM/workflow engine. Keep this business-domain
focused.

Frontend should render structured question definitions/state rather than
owning all branching logic.

------------------------------------------------------------------------

# 12. Adaptive Onboarding

The onboarding experience should feel like an intelligent business
interview.

Core sequence:

``` text
Identity
   ↓
Business Type
   ↓
Business Subtype
   ↓
Business Model
   ↓
Offerings
   ↓
Revenue
   ↓
Costs
   ↓
Demand / Capacity
   ↓
Customers
   ↓
Marketing
   ↓
Inflation / Economic Pressure
   ↓
Goals / Concerns
   ↓
Initial Snapshot
```

Not every user should see every section/question.

For example:

-   Restaurant may be asked about raw materials, waste and throughput.
-   Fashion retailer buying finished goods should be asked about
    supplier purchase costs, stock-related economics and returns rather
    than raw materials.
-   Education may be asked about students, classes, instructor cost and
    capacity.
-   Healthcare may be asked about appointments/patients, practitioners,
    consumables and capacity.
-   Manufacturing may be asked about raw materials, production volume
    and production capacity.

Hints must be industry-neutral unless intentionally tailored to the
selected subtype.

Bad generic hint:

``` text
Pizza, Burger, Drinks
```

Better generic hint:

``` text
Product lines, service groups, packages, plans, courses,
treatments, or other revenue-generating offerings.
```

------------------------------------------------------------------------

# 13. Minimum High-Value Onboarding Data

The goal is not maximum data collection. It is maximum simulation value
per question.

## Business Identity

-   business name
-   type
-   subtype
-   country
-   currency
-   timezone
-   business age/stage
-   approximate size

## Business Model

-   what/how the business sells
-   revenue model

## Offerings

-   offering groups/categories
-   optional individual offerings
-   average selling price where meaningful
-   average direct/unit cost where meaningful
-   approximate volume
-   revenue contribution where known

## Revenue

-   recent monthly revenue
-   typical monthly revenue
-   sales/transaction volume where relevant
-   trend
-   seasonality

## Costs

-   fixed costs
-   variable/direct costs
-   major cost drivers
-   subtype/capability-specific costs

## Capacity

Only when relevant.

Examples of capacity units:

-   orders
-   production units
-   students
-   appointments
-   billable hours
-   bookings
-   projects

## Customers / Demand

Only meaningful aggregated data should be collected.

Possible inputs:

-   approximate active customers
-   transactions
-   repeat/new mix
-   purchase frequency
-   acquisition/retention/churn where applicable

Do not require individual customer PII.

## Marketing

First determine whether the business spends on marketing.

If relevant:

-   monthly spend
-   channels
-   leads/conversions/acquired customers if known

## Economic Pressure / Inflation

This is first-class and must be collected carefully.

## Financial Commitments

Keep lightweight:

-   significant fixed commitments
-   loans/installments/long-term commitments where relevant

Do not build full accounting.

## Goals / Concerns

Examples:

-   increase profit
-   increase sales
-   control costs
-   pricing
-   handle inflation
-   marketing efficiency
-   growth
-   cash management
-   understand performance

Goals are AI/UX context, not deterministic financial truth.

------------------------------------------------------------------------

# 14. Unknown / Approximate Data

Do not force users to invent numbers.

Quantitative questions may support:

``` text
Exact
Approximate
Unknown / I don't know
Skip for now
```

Where useful, retain data provenance/quality such as:

``` text
value
source
confidence
observed_at
```

Potential source semantics:

``` text
USER_REPORTED
IMPORTED
EXTERNAL
DERIVED
```

Keep the implementation pragmatic.

Future Simulation and AI should be able to distinguish high-confidence
data from estimates.

------------------------------------------------------------------------

# 15. Flexible Data Granularity

Businesses must not be required to enter all products.

Supported conceptual granularity:

``` text
CATEGORY
DETAILED
MIXED
IMPORT_READY
```

UX names may be:

``` text
Quick Setup
Detailed Setup
Mixed
Import
```

`Quick Setup` should normally be the low-friction path.

Example category-level representation:

``` text
Offering Group: Men's Clothing

Average Selling Price
Average Purchase/Direct Cost
Monthly Units Sold
Revenue Contribution
```

or:

``` text
Offering Group: Premium Services

Average Selling Price
Average Direct Cost
Monthly Volume
Revenue Contribution
```

Individual products/services underneath are optional.

`MIXED` allows strategic offerings to be tracked individually while the
long tail remains aggregated.

Import architecture should be prepared for future
CSV/Excel/external-system ingestion without requiring it immediately.

------------------------------------------------------------------------

# 16. Offering Groups / Categories

Category must not be arbitrary free text on Product.

Businesses own their offering groups/categories.

Type/subtype-specific templates may provide initial suggestions, but
templates are defaults only.

Users should be able to:

-   add
-   rename
-   archive/remove safely

Generic Product/Offering data should reference a category/offering
group.

Do not hardcode restaurant categories globally.

------------------------------------------------------------------------

# 17. Individual Offerings / Products

Existing Product foundations should be reused where sensible.

Product/individual offering remains generic and optional.

Potential fields:

``` text
ID
BusinessID
OfferingGroupID / CategoryID
Name
Description
SellingPrice
Direct/UnitCost
Status
CreatedAt
UpdatedAt
```

Money should remain integer minor units where that convention already
exists.

Do not add restaurant-specific Product fields.

------------------------------------------------------------------------

# 18. Revenue

Business Service should support structured historical revenue
observations.

At minimum:

``` text
business
period
amount
optional offering group
optional offering
optional quantity/volume
source
```

Avoid duplicate truth. Derived metrics should be calculated rather than
redundantly persisted where practical.

------------------------------------------------------------------------

# 19. Costs

Support business cost structure.

At minimum distinguish:

``` text
FIXED
VARIABLE / DIRECT
```

Potential cost drivers vary by business capability:

-   raw materials
-   inventory purchases
-   consumables
-   labor
-   rent
-   utilities
-   shipping
-   packaging
-   platform fees
-   marketing
-   other

Do not assume every business has every cost type.

Allow appropriate business-owned custom cost categories.

------------------------------------------------------------------------

# 20. Capacity and Demand

Capacity must be modeled generically, not with restaurant-specific
tables.

Possible semantic capacity units:

``` text
orders
units produced
students
appointments
billable hours
bookings
projects
```

Capture current utilization/volume where useful.

Capacity is important for simulations: increased demand cannot produce
unlimited revenue when a business is capacity constrained.

------------------------------------------------------------------------

# 21. Customers

Customer modeling should remain lightweight and simulation-oriented.

Support concepts such as:

-   customer segments/types
-   approximate active customers
-   repeat/new mix
-   acquisition/retention metrics when relevant

Do not build a CRM.

Do not require individual customer PII for the core model.

------------------------------------------------------------------------

# 22. Marketing

Marketing data should be sufficient for future deterministic
simulations.

Potential observations:

``` text
period
channel
spend
optional leads
optional conversions
optional acquired customers
```

Do not build campaign-management software.

------------------------------------------------------------------------

# 23. Pricing History

Current price alone is insufficient for historical interpretation.

Where useful, support price observations/history so future systems can
understand:

``` text
price at time T
price change
cost change
volume change
```

Avoid unnecessary complexity.

------------------------------------------------------------------------

# 24. Inflation and Economic Context

Inflation is a first-class concern in Simora.

Do not model it as one global number.

Distinguish:

``` text
GENERAL_INFLATION
BUSINESS_COST_INFLATION
SELLING_PRICE_CHANGE
COST_DRIVER_INFLATION
```

Example:

``` text
General Inflation        +30%
Business Cost Inflation  +42%
Selling Price Change     +18%

Materials                +45%
Labor                    +25%
Rent                     +30%
Transportation           +38%
```

Also capture pricing-response lag where relevant:

``` text
Immediately
< 1 month
1–3 months
3–6 months
Difficult / constrained
```

This allows future deterministic modeling of margin pressure.

External economic data and business-observed data must remain distinct.

Conceptually:

``` text
Economic Context
├── EXTERNAL
├── BUSINESS_OBSERVED
├── USER_REPORTED
└── DERIVED
```

External values must not silently overwrite observed business reality.

------------------------------------------------------------------------

# 25. Monthly Business Check-in

Business state evolves over time.

Canonical model:

``` text
Initial Snapshot
      ↓
Monthly Observation
      ↓
Monthly Observation
      ↓
...
```

Core UX/domain principle:

> **Ask for changes, not everything again.**

Monthly check-in should reuse the adaptive questionnaire architecture.

Possible questions:

-   revenue this month
-   sales/volume change
-   major cost changes
-   supplier/input price changes
-   selling price changes
-   marketing spend
-   capacity changes
-   unusual business events

Follow-up questions should branch from answers.

Example:

``` text
Supplier prices changed +18%
      ↓
Which offering groups or cost drivers were affected?
```

Monthly questions must adapt to business
type/subtype/model/capabilities.

------------------------------------------------------------------------

# 26. Monthly Update State

Business Service should determine monthly reporting state.

Potential states:

``` text
DUE
IN_PROGRESS
COMPLETE
OVERDUE
```

It should be able to expose:

-   current reporting period
-   due/completion state
-   missing important observations
-   next recommended update

Notification delivery does not belong in Business Service.

Telegram or another adapter may later consume this state and notify the
user.

------------------------------------------------------------------------

# 27. Data Completeness and Simulation Readiness

Readiness must be deterministic, not an AI-generated score.

Conceptually distinguish:

``` text
PROFILE_COMPLETENESS
DATA_CONFIDENCE
SIMULATION_READINESS
```

Example UI:

``` text
Business profile       100%
Financial baseline      80%
Cost structure          75%
Demand data             60%
Economic context        90%

Overall completeness    82%
```

Missing-data recommendations should be actionable:

``` text
Adding average direct cost would improve pricing simulation accuracy.
```

Do not fabricate certainty.

------------------------------------------------------------------------

# 28. Business Snapshot

Business Snapshot is the official application-level boundary from
Business Service to future Simulation.

Conceptually:

``` text
BusinessSnapshot
├── profile
├── business_model
├── capabilities
├── offering_groups
├── optional offerings
├── revenue
├── costs
├── demand
├── capacity
├── customers
├── marketing
├── pricing
├── economic_context
├── latest observations
└── data quality/readiness
```

The exact contract should follow repository conventions.

Requirements:

-   tenant-safe
-   business-scoped
-   deterministic semantics
-   timestamps/periods where needed
-   no conflicting duplicated truth

> **Simulation Service must never read Business Service's database
> directly.**

It consumes Business data through an application/service contract.

------------------------------------------------------------------------

# 29. Dashboard / Workspace

The application entry point after completed onboarding is Dashboard.

Target navigation:

``` text
Dashboard

Business
├── Overview
├── Offerings
├── Categories
└── Customers

Finance
├── Revenue
└── Costs

Performance
├── Sales / Demand
├── Marketing
└── Economic Context

Updates
├── Monthly Check-in
└── History

Intelligence
├── Simulation
└── AI Assistant

Settings
└── Business Profile
```

Simulation and AI may remain future/coming-soon surfaces until their
increments are implemented.

Dashboard should use real available data and honest empty states.

Potential metrics:

-   revenue
-   costs
-   gross profit/margin where calculable
-   demand/sales volume
-   completeness/readiness
-   monthly update status
-   business cost inflation
-   selling-price change
-   deterministic margin-pressure indicators where supported

Never fabricate missing metrics.

------------------------------------------------------------------------

# 30. AI-Ready UX

At onboarding completion, the user should feel that Simora now
understands the business sufficiently to begin intelligent analysis.

Conceptual completion state:

``` text
Business model ready

Profile completeness
Data confidence
Simulation readiness

[ Go to Dashboard ]
[ Ask Simora ]   // future integration
```

AI itself must not be faked before the AI increment exists.

Future AI context should be based on:

``` text
Business Snapshot
+
Historical Observations
+
Economic Context
+
Simulation Results
      ↓
AI Explanation / Orchestration
```

------------------------------------------------------------------------

# 31. Simulation Service

Simulation Service owns deterministic simulations.

Potential categories:

``` text
Change Price
Discount
Marketing Budget
Cost Change
New Offering/Product
Demand Forecast
Inflation / Cost Pressure
```

Conceptual flow:

``` text
Scenario
   ↓
Business Snapshot
   ↓
Validation
   ↓
Deterministic Engine
   ↓
Metrics / Result
   ↓
AI Explanation
```

For the same:

``` text
business snapshot
+
scenario parameters
+
engine version
```

the deterministic result should be the same.

Gemini must not perform the source-of-truth mathematical simulation.

------------------------------------------------------------------------

# 32. Business Metrics

Potential metrics include:

``` text
CAC
LTV
Churn
Elasticity
Seasonality
Growth Rate
Conversion Rate
Marketing Response
Margin
Capacity Utilization
Inflation Gap / Margin Pressure
```

Do not invent formulas casually.

Each implemented metric should have:

-   definition
-   required inputs
-   formula
-   assumptions
-   limitations
-   implementation
-   tests

------------------------------------------------------------------------

# 33. AI Architecture

Target AI stack:

``` text
Gemini
+
Google ADK
+
MCP
```

Target flow:

``` text
User
  ↓
AI Agent
  ↓
Intent / Structured Task
  ↓
Tool Selection
  ↓
MCP / Application Tool
  ↓
Business / Simulation Service
  ↓
Deterministic Result
  ↓
AI Explanation
```

AI must not bypass service boundaries or query PostgreSQL directly.

ADK should orchestrate agents/workflows rather than scattering Gemini
calls through services.

------------------------------------------------------------------------

# 34. MCP

MCP is the intended AI-to-system tool boundary.

Potential future tools:

``` text
get_business_profile
get_business_snapshot
get_offering_groups
get_revenue
get_costs
get_marketing_data
get_economic_context
calculate_metrics
create_simulation
run_simulation
get_simulation_result
compare_simulations
```

MCP tools invoke application/service contracts, not arbitrary database
tables.

------------------------------------------------------------------------

# 35. Multi-Tenancy

Simora is multi-tenant.

Current relationship:

``` text
User
  ↓
Tenant / Business
```

Current product assumption remains approximately one primary
business/tenant per user unless a real multi-business requirement
emerges.

Never trust a browser-supplied `business_id` as authorization.

Resolve tenant/business from authenticated identity.

All repositories and use cases must preserve business isolation.

------------------------------------------------------------------------

# 36. User Service

User Service owns:

``` text
User
Identity
Tenant
Role
Permission
API Key
Authentication
Session / Refresh
Telegram Identity
```

Business Service must not absorb identity/auth responsibilities.

------------------------------------------------------------------------

# 37. Authentication

There are two separate concepts.

## User Authentication

Used for:

-   registration
-   login
-   JWT/session
-   frontend access

## Service Authentication

Used for trusted service-to-service calls.

Conceptually:

``` text
x-service-api-key
```

Do not use a user's JWT as a replacement for service authentication.

------------------------------------------------------------------------

# 38. Telegram Identity and Persistence

Telegram persistence must not store the application's JWT/access token.

Canonical identity flow:

``` text
Telegram user_id
       ↓
User Service
       ↓
Resolve/Create Telegram Identity
       ↓
User / Tenant
```

Telegram gateway calls User Service through application/API boundaries.

Telegram is an adapter.

------------------------------------------------------------------------

# 39. Telegram Onboarding vs PWA Onboarding

Telegram onboarding should remain lightweight.

Telegram may establish identity/tenant and open the application.

The full adaptive business interview belongs primarily in the PWA/Mini
App because it requires rich UI and potentially many conditional
questions.

Do not turn Telegram chat into a giant questionnaire.

------------------------------------------------------------------------

# 40. API Boundaries

Current preferred boundary:

``` text
PWA
 ↓
Panel HTTP API
 ↓
authenticated gRPC
 ↓
Business Service
```

Browser must not directly connect to gRPC.

Use explicit contracts.

Persistence models must not leak directly into external API contracts.

------------------------------------------------------------------------

# 41. Error Philosophy

Repositories should expose infrastructure/domain-relevant errors.

Application layer translates them into use-case semantics.

Do not swallow useful errors into generic responses such as:

``` json
{"message":"create product failed","data":{}}
```

Frontend should receive/display useful validation, conflict,
authorization, network and unexpected-error states without leaking
sensitive internals.

------------------------------------------------------------------------

# 42. Money and Numeric Data

Use integer minor units for money where already established.

Do not use floating-point money.

Clearly distinguish:

-   currency
-   percentages
-   quantities
-   rates
-   units

Historical observations need explicit periods and consistent semantics.

------------------------------------------------------------------------

# 43. Time Series / Period Modeling

Business history is first-class.

Monthly observations need a canonical period representation.

Avoid ambiguous date handling.

Prevent accidental duplicate observations for the same
business/metric/period where domain semantics require uniqueness.

Use timezone-aware application behavior where relevant.

------------------------------------------------------------------------

# 44. Database Architecture

Service-owned databases remain the rule.

Conceptually:

``` text
user-db
business-db
simulation-db   // when Simulation persistence is implemented
```

Do not create cross-service foreign-key coupling.

PostgreSQL is the primary system of record.

Redis may be used for cache/ephemeral coordination, not primary business
truth.

NATS may be used for meaningful asynchronous events.

------------------------------------------------------------------------

# 45. Infrastructure

Current/planned infrastructure:

``` text
PostgreSQL
Redis
NATS
Traefik
Docker Compose
```

Preference:

> Docker Compose over Docker Swarm.

Do not introduce infrastructure complexity without a concrete need.

------------------------------------------------------------------------

# 46. Events

Potential events include:

``` text
user.created
tenant.created
business.updated
business.monthly_update_due
business.monthly_updated
product.updated
simulation.created
simulation.completed
notification.requested
```

Only introduce event-driven flows where they provide real value.

Business Service should expose monthly due state; notification delivery
belongs to adapters/notification mechanisms.

------------------------------------------------------------------------

# 47. Go Architecture

Preferred conceptual dependency direction:

``` text
delivery
   ↓
application
   ↓
domain
   ↓
ports/interfaces

infrastructure → ports
```

Domain must not depend on:

-   PostgreSQL driver
-   Redis client
-   NATS client
-   Telegram SDK
-   Gemini SDK
-   frontend framework

Prefer clear incremental architecture over abstraction for its own sake.

------------------------------------------------------------------------

# 48. Repository Direction

The repository is a Go monorepo with existing structure that must be
inspected before modification.

Do not reorganize it merely to match an idealized target tree.

Current frontend path is:

``` text
front_end/pwa/
```

Preserve existing backend organization unless an approved increment
explicitly changes it.

------------------------------------------------------------------------

# 49. Migration Philosophy

Use forward-only migrations for shared/applied migration history.

Do not casually rewrite old migrations.

A disposable development database may be reset/squashed only when
explicitly chosen.

------------------------------------------------------------------------

# 50. Configuration / Secrets

Configuration is environment-based.

Never commit real secrets.

Typical configuration areas include:

``` text
USER_DB_URL
BUSINESS_DB_URL
SIMULATION_DB_URL

REDIS_URL
NATS_URL

TELEGRAM_BOT_TOKEN
TELEGRAM_WEBAPP_URL

GEMINI_API_KEY
service API keys
JWT/session configuration
```

Service API keys and tokens must not be hardcoded in source.

------------------------------------------------------------------------

# 51. Current Increment History

## Increment 00 --- Architecture

Architecture/service boundaries established.

## Increment 01 --- Contracts + Foundation

Base infrastructure/contracts established incrementally.

## Increment 02 --- User Service

Identity/auth/tenant/Telegram identity/service-auth foundations
implemented.

## Increment 03A --- Business Bootstrap & Boundary Stabilization

Completed.

Key outcomes:

-   normal registration and Telegram onboarding aligned
-   `tenant.created` used for Business bootstrap
-   Business bootstrap made idempotent
-   Telegram application-JWT persistence removed
-   Telegram identity proto flow migrated
-   service-auth/interceptor issue for new identity RPCs corrected

## Increment 03B --- Product Domain + Minimal PWA Foundation

Technical foundation implemented.

Key outcomes include:

-   generic Product in Business Service
-   money as integer minor units
-   tenant/business isolation
-   Panel HTTP → authenticated gRPC → Business Service
-   `front_end/pwa`
-   PWA/i18n/theme foundation
-   basic Product CRUD

03B UI was explicitly not considered the final Simora UX.

## Increment 03B.1 / Workspace Direction

The project direction was expanded to include:

-   frontend registration
-   business onboarding
-   dashboard/workspace
-   category references rather than free-text Product category
-   stronger design system
-   business profile completion

These decisions evolved further into the canonical Business-State
architecture described in this document.

## Increment 03C --- Complete Business Service + Adaptive Business Workspace

Implemented in the current working tree and ready for review/commit.

Verified outcomes:

-   Business Type + Subtype
-   Business Model
-   deterministic capability/driver resolution
-   backend-defined adaptive questionnaires with persisted resumable
    sessions and exact/approximate/unknown/skipped answers
-   adaptive browser/PWA onboarding and post-auth workspace routing
-   authenticated, Panel-only reconciliation of a missing Business after
    User Service revalidates the current user and tenant; orphaned JWTs
    cannot create Business rows
-   category, detailed, mixed and import-ready granularity semantics
-   category-level economics with optional individual offerings
-   structured revenue, cost, demand, capacity, customer, marketing,
    pricing, economic and unusual-event observations
-   explicit period, source and quality metadata
-   monthly check-ins and deterministic due/in-progress/complete/overdue
    state
-   deterministic completeness, confidence and simulation-readiness
    scores with actionable recommendations
-   tenant-scoped Business Snapshot over gRPC and Panel HTTP
-   simulation-only service-authenticated snapshot RPC that is not
    exposed through Panel HTTP
-   responsive `fa-IR`/`en-US` Business Workspace pages for the domains
    above
-   database constraints for ownership, value shape, source, quality and
    active category-name uniqueness

Verified on 2026-09-18:

-   `go test -p 1 ./...` passes against the local PostgreSQL test
    databases, which are now isolated as `simora_user_db_test` and
    `simora_business_db_test`
-   targeted Business State, entity, product-repository and gRPC tests
    pass
-   PWA unit tests, ESLint and production build pass
-   `git diff --check` passes

Runtime integration verified through the real PWA proxy and running
Panel/User/Business services:

-   registration produced an incomplete Business profile and a resumable
    onboarding questionnaire
-   a controlled unpublished `tenant.created` scenario left a legitimate
    tenant in User DB with no Business row
-   login plus `GET /business/profile` revalidated that tenant through User
    Service, created exactly one tenant-scoped Business, and allowed
    onboarding to load
-   the temporary runtime verification accounts were removed afterward

The Go integration packages share their dedicated test databases, so the
repository-wide suite should still run with `-p 1`. Test bootstrap refuses
database names without the `_test` suffix and therefore cannot truncate the
development databases.

Important local-state note: before test isolation was added, the integration
suite was pointed at the development databases and its cleanup removed the
existing local users, tenants and businesses. Those deleted user credentials
cannot be reconstructed from `tenant.created`; local developers affected by
that cleanup must clear the stale browser token and register again once.

Deferred intentionally:

-   CSV/Excel/external-system import workflows
-   external economic-data ingestion
-   vertical-specific operational modules
-   deterministic Simulation implementation (Increment 04)
-   Gemini/ADK and MCP layers (later increments)

------------------------------------------------------------------------

# 52. Next Major Increment

After Business Service is complete and Business Snapshot semantics are
stable:

## Increment 04 --- Deterministic Simulation Engine

Implement simulation models incrementally, potentially including:

-   price change
-   discount
-   marketing budget
-   cost change
-   inflation/cost pressure
-   new offering/product
-   demand forecast
-   scenario comparison
-   deterministic metrics
-   tests
-   simulation persistence where required

Simulation must consume Business Service through contracts, never
through direct Business DB access.

------------------------------------------------------------------------

# 53. Later Roadmap

## Increment 05 --- Gemini + ADK

-   agents
-   workflows
-   structured outputs
-   intent interpretation
-   scenario planning
-   deterministic-result explanation

## Increment 06 --- MCP

-   Business tools
-   Simulation tools
-   metric/result retrieval
-   application-level boundaries

## Increment 07 --- Telegram Completion

-   notifications
-   Mini App launch
-   AI conversation
-   monthly-update reminders
-   quick actions

## Increment 08 --- Web/PWA Intelligence UX

The PWA already exists earlier than the original roadmap anticipated.

This later increment should focus on advanced UX rather than creating a
second frontend:

-   simulation builder
-   scenario comparison
-   charts/results
-   AI assistant
-   advanced dashboards
-   Telegram adapter polish
-   PWA production polish

## Increment 09 --- Integration

Critical E2E flows:

``` text
Browser/PWA
 → register/login
 → adaptive onboarding
 → business snapshot
 → simulation
 → AI explanation

Telegram
 → identity
 → open Mini App
 → business/monthly update
 → simulation
 → AI/result
 → notification
```

## Increment 10 --- Production Hardening

-   validation
-   security
-   observability
-   rate limiting
-   backups
-   health checks
-   production Docker configuration
-   E2E tests
-   documentation

------------------------------------------------------------------------

# 54. Explicit Non-Goals for Business Service

Do not turn Business Service into a vertical ERP.

Do not implement as generic Business foundation:

-   full Inventory system
-   Order management
-   POS
-   Supplier ERP
-   Accounting ledger
-   Payroll
-   Recipe domain
-   Menu domain
-   restaurant tables/reservations
-   patient medical records
-   LMS
-   manufacturing ERP
-   CRM

Vertical-specific information may appear as generic cost drivers,
capacity metrics, offering structures or questionnaire branches when
required for simulation.

------------------------------------------------------------------------

# 55. What Not To Do

Do not:

1.  Turn Simora into a giant Telegram chatbot.
2.  Store application JWTs in Telegram persistence.
3.  Make Gemini responsible for exact calculations.
4.  Let AI directly access databases.
5.  Couple Business domain to Telegram.
6.  Couple Business domain to Gemini.
7.  Use user JWT as service authentication.
8.  Create separate Telegram and browser frontends.
9.  Require every product/SKU to be entered.
10. Treat every business as a restaurant.
11. Hardcode questionnaire logic throughout frontend components.
12. Ask irrelevant questions for a business subtype.
13. Force users to invent unknown numeric data.
14. Treat general inflation as identical to business cost inflation.
15. Overwrite observed business data with external economic data.
16. Make Simulation read Business DB directly.
17. Introduce microservice complexity without a reason.
18. Rewrite migration history casually.
19. Make giant unrelated commits.
20. Add entities only because they sound useful.
21. Build fake AI simulations that invent numbers.
22. Report a future/deferred capability as implemented.

------------------------------------------------------------------------

# 56. Important Product Principles

## Principle A --- Minimum High-Value Data

> Ask only for information that materially improves business
> understanding, simulation, or decision support.

## Principle B --- Adaptive, Not Generic

> Questions should adapt to Business Type, Subtype, Business Model,
> capabilities, prior answers and missing data.

## Principle C --- Flexible Granularity

> Category-level aggregated data is valid. Individual products are
> optional.

## Principle D --- State Over Time

> A business is not a one-time form. Monthly observations update the
> business model over time.

## Principle E --- Inflation Is First-Class

> General inflation, business cost inflation, cost-driver inflation and
> selling-price changes are distinct concepts.

## Principle F --- Honest Data Quality

> Unknown and approximate data must be represented honestly.

## Principle G --- Deterministic Before AI

> Business data → deterministic model → AI interpretation.

------------------------------------------------------------------------

# 57. Instructions for the Next AI / Codex Session

First:

1.  Read this document completely.
2.  Inspect the actual repository.
3.  Do not immediately rewrite code.

Then audit:

``` text
1. Current architecture
2. Current repository structure
3. What already exists
4. What conflicts with this handoff
5. What can be reused
6. What should be refactored
7. What is missing
8. Current migration state
9. Current API/proto state
10. Recommended next coherent implementation phase
```

For every major increment:

``` text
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
Handoff Update
 ↓
Next Increment
```

When a significant architectural choice is ambiguous, explain the
tradeoff before silently introducing a major new pattern.

------------------------------------------------------------------------

# 58. Handoff Maintenance Rule

This file is canonical and must evolve with verified implementation.

At the end of a major increment:

-   update current status
-   record architecture that was actually implemented
-   distinguish implemented vs deferred
-   update technical debt
-   update next increment

Do not update the handoff merely to match an aspirational prompt.

Do not leave obsolete and new architecture both presented as current.

Historical decisions may remain only when clearly marked as historical
and useful.

------------------------------------------------------------------------

# 59. Definition of Done --- Business Foundation

Business foundation is ready for Simulation when:

-   PWA registration works
-   login works
-   incomplete users enter onboarding
-   completed users enter Dashboard
-   Business Type and Subtype exist
-   Business Model exists
-   relevant capabilities/drivers are resolved
-   adaptive questions work
-   onboarding can resume
-   category-level data works without individual products
-   individual products remain optional
-   revenue/cost history can be represented
-   demand/capacity can be represented where relevant
-   customers/marketing can be represented at useful aggregate level
-   inflation/economic context is represented correctly
-   monthly check-in works
-   monthly due state is available
-   data quality/completeness is deterministic
-   Business Snapshot exists
-   tenant/business isolation is tested
-   frontend/backend work end-to-end
-   Business Snapshot can be consumed by future Simulation without
    direct DB access

------------------------------------------------------------------------

# 60. Final System Vision

``` text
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
          │ Browser / PWA  │                 │ Same Frontend   │
          └───────┬────────┘                 └────────┬────────┘
                  │                                   │
                  └─────────────────┬─────────────────┘
                                    │
                               Panel / API
                                    │
             ┌──────────────────────┼──────────────────────┐
             │                      │                      │
      ┌──────▼───────┐      ┌──────▼─────────┐     ┌─────▼──────────┐
      │ User Service │      │Business Service│     │ Simulation     │
      │ Identity/Auth│      │Business State  │     │ Service        │
      └──────────────┘      └──────┬─────────┘     └─────┬──────────┘
                                   │                     │
                            Business Snapshot      Deterministic
                                   │                  Engine
                                   └──────────┬──────────┘
                                              │
                                      ┌───────▼────────┐
                                      │ AI Layer       │
                                      │ Gemini + ADK   │
                                      │ + MCP          │
                                      └───────┬────────┘
                                              │
                                       Explanation /
                                        Orchestration
                                              │
                                              ▼
                                             User
```

------------------------------------------------------------------------

# 61. One-Sentence Product Definition

> **Simora is a Telegram-first business decision platform that
> continuously models how a business works, maintains its economic state
> over time, runs deterministic simulations, and uses Gemini-powered
> agents to explain and support business decisions.**

------------------------------------------------------------------------

# 62. Final Rule

Do not optimize for building the largest system.

Optimize for:

``` text
Adaptive Business Data
        ↓
Reliable Business State
        ↓
Historical Observations
        ↓
Deterministic Business Snapshot
        ↓
Deterministic Simulation
        ↓
AI Interpretation
        ↓
Clear Decision
```

The system must remain trustworthy, understandable, testable, extensible
and pleasant to use.

That is the core of Simora.
