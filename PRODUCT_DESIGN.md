# PRODUCT DESIGN: ARCHETYPE

## 1. PRODUCT NAME

**Candidates:**
1. Protocol Zero
2. Syntagma
3. Kinetica
4. Vellum Clinical
5. Archetype
6. Eidos
7. Lattice Health
8. Variant
9. Nodal
10. Praxis

**Chosen Name:** Archetype
**Why it wins:** It commands authority and precisely describes the product’s function: creating the master structural model from which all downstream clinical trial operations are generated.

## 2. THE BIG IDEA

Designing a clinical trial today relies on static, unstructured text documents, creating a cascading chain of manual translation, errors, and costly protocol amendments. Archetype introduces Object-Oriented Protocol Design. By treating a clinical trial not as a text document, but as a relational database of clinical variables, operational constraints, and regulatory logic, Archetype allows pharmaceutical companies to design trials that are computationally verified for consistency, instantly translatable into downstream data systems, and optimized for patient enrollment before a single site is activated.

## 3. THE PROBLEM

Bringing a new therapeutic to market costs over $1 billion, yet the foundation of every clinical trial—the protocol—is drafted in Microsoft Word. This creates massive systemic inefficiency. A 150-page protocol is riddled with hidden dependencies. If a Medical Director adjusts a pharmacokinetic blood-draw window on page 14, they must manually hunt down and update the schedule of assessments on page 42, the lab manual on page 80, and the statistical analysis plan on page 110.

Because these dependencies are managed by human memory and email threads, contradictions slip through. As a result, over 60% of clinical trials require at least one protocol amendment. Each amendment halts the trial, costs upwards of $500,000, and delays the therapeutic's time-to-market by an average of 90 days. The operational pain is massive cross-functional reconciliation; the emotional pain is watching brilliant scientific minds reduced to bureaucratic copy-editors; the hidden cost is the delay of life-saving medicine due to simple administrative friction.

## 4. THE BREAKTHROUGH

The non-obvious leap is moving the industry from Document-Centric design to Compute-Centric design.

Archetype’s product thesis is that a clinical protocol is fundamentally a software application waiting to be compiled. We divorce the trial logic from the presentation layer. In Archetype, users build a visual graph of cohorts, endpoints, dosages, and visits. The system acts as a deterministic compiler. If an inclusion criteria contradicts an endpoint, the system throws a "compilation error" in real-time. The required FDA-compliant Word document is merely one exportable "view" of this database. The true breakthrough is that this structured logic can also compile directly into the Electronic Data Capture (EDC) system, turning a 12-week database build into a 10-second API call.

## 5. PRIMARY USERS

### The Medical Director (The Architect)
- **Who they are:** Senior physician-scientist responsible for the trial’s scientific integrity.
- **What they are trying to achieve:** Prove the safety and efficacy of the molecule.
- **What frustrates them now:** Having to read 100 pages of boilerplate to find the 4 pages of actual science.
- **What they fear:** A poorly designed trial that fails to prove efficacy despite a working drug (Type II error) due to operational bottlenecks.
- **What success looks like:** Clean data, high patient retention, fast FDA clearance.
- **Why they would switch:** Archetype allows them to manipulate trial variables like a dashboard, visually testing how tightening a biomarker requirement impacts the available patient pool.

### The Clinical Operations Lead (The Executor)
- **Who they are:** The logistical backbone who manages the clinical sites and budgets.
- **What they are trying to achieve:** Execute the trial on time and under budget.
- **What frustrates them now:** Vague or contradictory protocols that cause clinical sites to make errors, resulting in protocol deviations.
- **What they fear:** Finding out three months into a trial that the protocol is physically impossible for site nurses to execute.
- **What success looks like:** Zero protocol deviations, rapid site activation.
- **Why they would switch:** Archetype flags logistical impossibilities (e.g., scheduling a 4-hour infusion and a fasted blood draw in an overlapping window) during the design phase.

### The Principal Medical Writer (The Translator)
- **Who they are:** The specialist who formats the science for regulatory bodies.
- **What they are trying to achieve:** Publish an unassailable, compliant, perfectly formatted document.
- **What frustrates them now:** Version control hell; merging comments from Biostats, Regulatory, and Medical into one document.
- **What they fear:** Missing a cascading text update that results in a regulatory rejection.
- **What success looks like:** A zero-defect submission.
- **Why they would switch:** Archetype automates the cross-referencing. Updating a variable in the data model updates every textual reference instantly.

## 6. HERO USER JOURNEY

Dr. Aris is tasked with adding a pediatric cohort to an active Phase II oncology trial. Today, this means opening "Protocol_v4_Final_FINAL_JD_Comments.docx". Instead, he logs into Archetype. The interface resembles a high-density IDE. He selects the trial and adds a new "Cohort Object" labeled Pediatric.

He duplicates the adult treatment arm, dragging it under the new cohort. Instantly, the right-hand Inspector pane glows amber with a system warning: *"Constraint Violation: Total blood draw volume for Day 1 assessments (45mL) exceeds pediatric safety limits for this weight class."*

Aris clicks the warning. Archetype highlights the specific pharmacokinetic tests causing the overage. He removes two exploratory biomarker tests. The amber warning clears. In the background, Archetype automatically updates the Schedule of Activities matrix, rewrites the site lab manual summary, and logs the rationale for the change.

Sarah, the Clinical Ops Lead, receives a digest. She sees the exact operational diff: *Biomarker tests removed.* Archetype projects this will reduce central lab costs by $120,000. Aris hits "Publish." The system compiles the XML for the EDC system and generates a perfect, redlined PDF for the Institutional Review Board. A process that takes three weeks across four departments was resolved with mathematical precision in twenty minutes.

## 7. CORE FEATURES

**Must-have Core:**
- **Relational Protocol Graph:** The visual builder where users define objectives, endpoints, eligibility criteria, and visit schedules as interconnected data objects.
- **Dependency Engine:** A deterministic rules engine that forces logical consistency (e.g., an endpoint must have a corresponding assessment; an assessment must be mapped to a specific visit).

**Power Features:**
- **Enrollment Impact Simulator:** Connects protocol eligibility rules to anonymized EHR databases. As you adjust an inclusion criteria, a graph dynamically shows the projected drop in available patients across global sites.
- **EDC Auto-Compiler:** Maps protocol objects to CDISC standards, exporting a build file that automatically configures systems like Medidata Rave.

**Invisible Infrastructure Features:**
- **Bi-Temporal Versioning:** Tracks both *when* a change was made and *what* time period the change applies to. Allows total state reconstruction for regulatory audits.

**Delight Features:**
- **Traceability Inspector:** Click any paragraph in the final exported document to see a visual tree of the data objects, user decisions, and approvals that generated that specific sentence.

## 8. SIGNATURE EXPERIENCES

- **The Ripple Diff:** When a user proposes a change, Archetype does not show a simple text redline. It presents a "Ripple Diff"—a visual blast radius showing exact operational downstream impacts. It displays text changes, budget impact, patient pool impact, and required system updates in a single, high-density modal.
- **Semantic Time-Travel:** A timeline scrubber at the top of the interface. Dragging it backwards physically rebuilds the protocol logic state to that exact second, allowing users to answer the regulatory question: "What did we know, and when did we know it?"
- **Ghost Drafts:** When reviewing a complex protocol, users can toggle "Ghost" mode to overlay the statistical analysis plan directly on top of the clinical design, ensuring the math perfectly maps to the biology.

## 9. UX / UI SYSTEM

Archetype rejects standard consumer SaaS aesthetics. It looks and behaves like professional engineering software.
- **Information Architecture:** Object-first, not document-first. The left sidebar is a structural tree of trial components. The center canvas is a node-based logic editor or a data-grid. The right panel is a contextual inspector.
- **Design Language:** Swiss typography principles. High density, structural grids. Muted palette (slate, charcoal, parchment) to reduce eye strain. Action colors are restricted to clinical blue and deep amber.
- **Interaction Patterns:** Keyboard-first navigation. A global command palette (`Cmd+K`) allows users to instantly search variables, trigger simulations, or jump without touching the mouse.
- **Typography:** Inter for UI elements, JetBrains Mono for clinical variables and system identifiers. This distinguishes narrative text from computed data.
- **Empty States:** No illustrations. Empty states provide immediate keyboard shortcuts and contextual templates to start building objects.

## 10. TECHNICAL ARCHITECTURE

- **Frontend Stack:** React with WebGL for dependency graph rendering. Zustand for heavily memoized state management, crucial for handling thousands of deeply nested trial variables without lag.
- **Backend Stack:** Go for the core rules engine and API (extreme concurrency and low latency).
- **Database:** PostgreSQL for standard transactional data and bi-temporal versioning. Neo4j for mapping complex medical ontology and dependency networks.
- **Event System:** Apache Kafka for event streaming, ensuring every system mutation is immutable and strictly ordered for audit logging.
- **Security & Compliance:** AWS GovCloud deployment option. End-to-end encryption. Strict adherence to 21 CFR Part 11. Single-tenant architecture available for absolute data isolation.
**Fit Rationale:** A clinical trial protocol dictates human safety and millions of dollars. The architecture prioritizes determinism, auditability, and absolute state control over rapid iteration frameworks.

## 11. INTELLIGENCE LAYER

AI in Archetype is strictly bounded. We do not use LLMs to invent clinical hypotheses or dictate drug dosages.
- **Where it is used:** NLP is used for Entity Extraction to onboard legacy Word protocols. A fine-tuned model identifies cohorts, visits, and endpoints, proposing a structured database draft.
- **Where it is NOT used:** The Dependency Engine. Logical constraints are handled by a hard-coded, deterministic rules engine.
- **Human-in-the-Loop:** Every AI-extracted data point is marked "Provisional" (visualized with a dashed yellow underline) and requires explicit human verification to enter the compiled state.
- **Explainability:** The system stores the exact text snippet and confidence score that generated an object, maintaining an unbroken chain of custody.

## 12. DIFFERENTIATION MAP

- **Incumbents (Veeva Vault, Documentum):** Document management systems. They treat the protocol as a PDF. They manage the file but have no understanding of its contents.
- **Point Solutions (CTMS):** Execute trials but rely on humans to manually input protocol logic from a Word document.
- **Archetype’s Position:** Archetype sits upstream of both. It creates a new category: **Compute-Aided Clinical Design (CACD)**. We do not store documents; we store the logic that generates documents and configures execution systems.

## 13. MONETIZATION

- **Pricing Logic:** B2B Enterprise Hybrid.
- **Platform Fee:** $250k/year for the core Archetype operating system, providing access to the builder, versioning, and compliance engines.
- **Compute & Export Fee:** $40k per trial compiled. This scales perfectly with value created, as avoiding a single protocol amendment saves the sponsor $500k+.
- **Enterprise Expansion:** Begin with Phase I/II trials (smaller, agile teams). Expand to Phase III (massive global trials) once trust is established.
- **Retention Loop:** Once a sponsor uses Archetype to auto-generate EDC builds, churning means reverting to months of manual database programming.

## 14. GO-TO-MARKET

- **Wedge:** Mid-cap Biotech companies ($500M-$2B valuation) that outsource their operations to Contract Research Organizations (CROs). They desperately need to maintain control over trial design.
- **Early Adopters:** Chief Medical Officers and VPs of Clinical Operations who recently suffered a costly protocol amendment.
- **Launch Strategy:** Direct enterprise sales. Secure 3 pilot programs. Run a shadow parallel design: let the sponsor design their trial the old way, while Archetype builds it in the platform. Present the "Ripple Diff".
- **Trust-Building Assets:** SOC2 Type II, HIPAA, and 21 CFR Part 11 certification prior to launch. Publish white-papers on trial simulation accuracy.

## 15. MOAT

Archetype’s moat is neither AI nor simple first-mover advantage. It is an **Integration and Ontology Moat**.
To replicate Archetype, a competitor would not just need a good UI; they would need to build custom compilers that translate protocol logic into proprietary XML standards of legacy EDC systems (Medidata, Oracle). As Archetype processes more trials, its internal medical ontology becomes richer, allowing faster onboarding. Once embedded, it becomes the operational source of truth for the entire R&D pipeline.

## 16. RISKS AND TRADEOFFS

- **Adoption Risk:** Medical writers are deeply entrenched in Microsoft Word.
  *Mitigation:* Build a flawless, two-way Word integration. Users can export the database to Word, make textual adjustments, and Archetype will parse the document back, flagging any edits that break the underlying data logic.
- **Technical Risk:** The combinatorial explosion of trial complexity in oncology and rare diseases can break strict relational models.
  *Mitigation:* Introduce "Custom Override" nodes that allow users to break rules, provided they attach a mandatory textual justification for the regulatory audit log.
- **Tradeoff:** High initial onboarding friction. Setting up the platform requires mapping the sponsor’s specific clinical standards into the system, sacrificing day-one plug-and-play simplicity for absolute operational rigor.

## 17. VERSION ROADMAP

- **V1 (The Compiler):** Focus entirely on Internal Consistency. The Relational Graph, Dependency Engine, and flawless Word/PDF export. Solves the pain of document version control and internal logic errors.
- **V2 (The Simulator):** Introduce Enrollment Impact Simulator. Connect rules engine to third-party EHR data lakes to provide predictive analytics on site feasibility.
- **V3 (The Orchestrator):** Deploy EDC Auto-Compiler. Connect directly to execution systems, turning Archetype into the control panel for the live trial.

## 18. AWARD-WINNING PRESENTATION LAYER

- **Homepage Hero Section:** A stark, dark-themed canvas. In the center, a beautifully rendered, glowing structural graph of a clinical protocol. As the cursor moves, a specific node (Dosage) is adjusted, and a wave of updated calculations ripples across the graph instantly.
- **12-Word Tagline:** Design clinical trials with code-level precision. Eradicate errors. Accelerate life-saving science.
- **Premium One-Paragraph Description:** Archetype is the first computational operating system for clinical trial design. By replacing static text documents with an object-oriented relational database, Archetype allows pharmaceutical teams to architect protocols that are mathematically consistent, instantly auditable, and inherently linked to downstream execution systems. We turn the administrative burden of clinical research into a precision engineering discipline, removing months of friction between a breakthrough hypothesis and the patients who need it.
- **30-Second Pitch:** Right now, the most advanced therapeutics in the world are delayed because the trials required to test them are designed in Microsoft Word. Human error creates protocol amendments; amendments delay trials by months and cost millions. Archetype shifts the industry from document-centric to compute-centric design. You build the trial logic visually, the system mathematically guarantees its consistency, and it auto-compiles the documentation and database builds instantly. We save pharma companies six months of manual labor per trial, getting drugs to patients faster.
- **Judge-Facing Explanation:** Archetype deserves recognition because it solves an invisible, systemic crisis in global healthcare through pure product architecture. It does not rely on vague AI promises. Instead, it applies the proven principles of software engineering—object orientation, dependency mapping, and continuous integration—to biological research. It represents a paradigm shift in how high-stakes, regulated data is orchestrated, proving that enterprise design can be deeply technical, visually elegant, and profoundly consequential.
