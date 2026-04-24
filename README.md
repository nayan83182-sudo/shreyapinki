# Archetype - Compute-Aided Clinical Design (CACD)

**The most advanced open-source clinical trial protocol design platform.**

![Version](https://img.shields.io/badge/version-1.0.0--alpha-blue.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)
![Go](https://img.shields.io/badge/go-1.19+-blue.svg)
![React](https://img.shields.io/badge/react-18.2+-61dafb.svg)

## 🧬 The Big Idea

Designing a clinical trial today relies on static, unstructured text documents, creating a cascading chain of manual translation, errors, and costly protocol amendments. **Archetype introduces Object-Oriented Protocol Design**.

By treating a clinical trial not as a text document, but as a relational database of clinical variables, operational constraints, and regulatory logic, Archetype allows pharmaceutical companies to design trials that are:
- ✅ Computationally verified for consistency
- ✅ Instantly translatable into downstream data systems  
- ✅ Optimized for patient enrollment before a single site is activated

## 🚀 Core Features

### Phase 1: Foundation (✅ Implemented)

#### 1. **Dependency Engine**
Deterministic rules engine for protocol consistency checking:
- Endpoint-Assessment mapping validation
- Visit-Assessment scheduling verification
- Cohort eligibility consistency checks
- Pediatric blood volume safety limits
- Visit timing conflict detection

#### 2. **Object-Oriented Protocol Model**
First-class objects for all protocol components:
- `Cohort` - Study populations with inclusion/exclusion criteria
- `Endpoint` - Primary, secondary, exploratory endpoints
- `Visit` - Study visits/timepoints with windows
- `Assessment` - Clinical procedures and measurements
- `Constraint` - Rules and validation logic

#### 3. **Bi-Temporal Versioning**
Complete audit trail for regulatory compliance:
- Valid-time tracking (when changes are effective in real world)
- Transaction-time tracking (when changes were recorded)
- Semantic time-travel queries
- Full state reconstruction for audits

#### 4. **Relational Protocol Graph**
Structured representation of trial dependencies:
- Visual node-based editing (UI placeholder)
- Real-time validation feedback
- Impact propagation analysis

### Phase 2: Intelligence (🔮 Roadmap)

- **Enrollment Impact Simulator** - EHR database connectivity
- **Ripple Diff System** - Visual change impact analysis
- **EDC Auto-Compiler** - CDISC-standard exports
- **Legacy Protocol Importer** - AI-powered document parsing

### Phase 3: Enterprise (🔮 Roadmap)

- **21 CFR Part 11 Compliance** - Electronic signatures, audit trails
- **Multi-tenant Architecture** - Enterprise isolation
- **Real-time Collaboration** - Multi-user editing

## 🏗️ Technical Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Frontend (React/Next.js)                 │
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────┐    │
│  │ Protocol    │  │ Validation   │  │ Bi-Temporal     │    │
│  │ Tree View   │  │ Inspector    │  │ Timeline        │    │
│  └─────────────┘  └──────────────┘  └─────────────────┘    │
└─────────────────────────────────────────────────────────────┘
                            ↓ HTTP/REST API
┌─────────────────────────────────────────────────────────────┐
│                      Backend (Go)                            │
│  ┌─────────────────┐  ┌─────────────────┐                  │
│  │ Dependency      │  │ Bi-Temporal     │                  │
│  │ Engine          │  │ Version Store   │                  │
│  │ • 6 Rules       │  │ • Time Travel   │                  │
│  │ • Real-time     │  │ • Audit Trail   │                  │
│  └─────────────────┘  └─────────────────┘                  │
└─────────────────────────────────────────────────────────────┘
```

## 🛠️ Quick Start

### Prerequisites
- Go 1.19+
- Node.js 18+
- Docker & Docker Compose (optional)

### Backend Setup

```bash
cd backend

# Install dependencies
go mod tidy

# Build
go build -o archetype-backend .

# Run
./archetype-backend
# Server starts on http://localhost:8080
```

### Frontend Setup

```bash
cd frontend

# Install dependencies
npm install

# Run development server
npm run dev
# App available at http://localhost:3000
```

### Docker Deployment

```bash
docker-compose up --build
```

## 📡 API Endpoints

### Health Check
```bash
GET /api/health
```

### Get System State
```bash
GET /api/state
```

### Validate Protocol
```bash
GET /api/protocol/validate
GET /api/protocol/validate?protocol_id=<id>
```

### Get Protocol by ID
```bash
GET /api/protocol/<id>
```

### Get Version History
```bash
GET /api/protocol/<id>/history
```

### Time Travel Query
```bash
GET /api/protocol/<id>/time-travel?at=2024-01-15T10:30:00Z
```

## 🔬 Example Validation Output

```json
{
  "valid": false,
  "errors": [
    {
      "object_id": "v1",
      "object_type": "visit",
      "rule": "visit_timing_consistency",
      "message": "Visit 'Screening' has negative day value: -14",
      "severity": "error"
    }
  ],
  "warnings": [
    {
      "object_id": "v3",
      "object_type": "visit",
      "rule": "pediatric_blood_volume_limit",
      "message": "Total blood draw volume for Day 1 Assessment (40.0mL) approaching pediatric safety limits",
      "severity": "warning"
    }
  ]
}
```

## 📊 Sample Protocol

The system includes a pre-loaded sample protocol:
- **Name**: ARCHETYPE-001: Phase II Oncology Trial
- **Cohorts**: Adult Phase II, Pediatric
- **Endpoints**: Progression-Free Survival (primary)
- **Visits**: Screening, Day 1 Baseline, Day 1 Assessment
- **Assessments**: CBC, PK Blood Draw, Tumor Imaging, Biomarker Panel

## 🎯 Key Differentiators

| Feature | Traditional (Word/PDF) | Archetype |
|---------|----------------------|-----------|
| Consistency Checking | Manual review | Real-time automated |
| Change Impact | Unknown until implemented | Immediate visibility |
| Version Control | File-based | Bi-temporal database |
| Downstream Systems | Manual data entry | Auto-compilation |
| Audit Trail | Email threads | Complete reconstruction |

## 📖 Documentation

- [Product Design Document](PRODUCT_DESIGN.md)
- API Documentation (coming soon)
- User Guide (coming soon)

## 🤝 Contributing

We welcome contributions! Please read our contributing guidelines before submitting PRs.

### Development Priorities
1. Interactive graph visualization (WebGL/D3.js)
2. Schedule of Activities matrix editor
3. CDISC/EDC export compilers
4. EHR integration for enrollment simulation

## 📄 License

MIT License - see LICENSE file for details.

## 🏆 Vision

> "Design clinical trials with code-level precision. Eradicate errors. Accelerate life-saving science."

Archetype is building the future of clinical trial design where protocols are computable, verifiable, and instantly actionable across the entire clinical development ecosystem.

---

**Built with ❤️ for the clinical research community**

*Version 1.0.0-alpha - Foundation Release*
