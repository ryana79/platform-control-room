# Platform Control Room — Self-Service Cloud Platform Engineering Portal

[![Backend CI](https://github.com/ryana79/platform-control-room/actions/workflows/backend-ci.yml/badge.svg)](https://github.com/ryana79/platform-control-room/actions/workflows/backend-ci.yml)
[![Frontend CI](https://github.com/ryana79/platform-control-room/actions/workflows/frontend-ci.yml/badge.svg)](https://github.com/ryana79/platform-control-room/actions/workflows/frontend-ci.yml)
[![Policy Check](https://github.com/ryana79/platform-control-room/actions/workflows/policy-check.yml/badge.svg)](https://github.com/ryana79/platform-control-room/actions/workflows/policy-check.yml)
[![Live Demo](https://img.shields.io/badge/live%20demo-platformcontrolroom.com-0ea5e9)](https://platformcontrolroom.com)

[Open the dashboard](https://platformcontrolroom.com/) · [Inspect the recovery lab](#replica-recovery-lab) · [Read the controller](operator/main.go)

Start with **Create Workload**, review the generated deployment files, then open **Policy Center** to see which checks block a release. The portal brings workload intake, policy validation, GitOps delivery, drift visibility and cost governance together.

**Measured recovery.** In a separate kind cluster, the Go controller restored a scaled-down workload in a median of **1.99 seconds** across [five runs](https://github.com/ryana79/platform-control-room/actions/runs/50542057817). The hosted dashboard does not run this experiment.

```mermaid
flowchart LR
  A[Scale request] --> B[Deployment below minimum]
  B --> C[Go controller polls namespace]
  C --> D{Opted in?}
  D -->|Yes| E[Restore minimum replicas]
  D -->|No| F[Leave unchanged]
  E --> G[Measure rollout completion]
```

The default demo is free: no Azure subscription, no Azure credentials, and no paid resources are required.

### Troubleshooting the demo

If the primary site is unavailable, check the frontend and API separately.
- Vercel fallback: `https://frontend-mu-red-aue4awuyha.vercel.app`
- API health: `https://backend-five-roan-90.vercel.app/health`

## Why This Project Exists

Platform teams need repeatable workload onboarding, policy guardrails, GitOps delivery, drift visibility, and cost governance. Platform Control Room demonstrates those workflows end to end using a real backend, database-backed state, generated files, local Kubernetes, ArgoCD, Gatekeeper, and Conftest.

## Engineering Highlights

- Full-stack platform portal with Next.js, TypeScript, FastAPI, SQLAlchemy, SQLite/Postgres, Docker, Vercel, and Neon.
- 25 REST API routes for workload onboarding, artifact generation, policy checks, GitOps status, drift detection, activity, and cost reporting.
- Generates Terraform tfvars, Helm values, Kubernetes manifests, and ArgoCD Application YAML from each workload request.
- 7 GitHub Actions workflows covering backend tests, frontend lint/build, Terraform validation, Conftest policy checks, cost reports, drift checks, and the Azure connector plan.
- Hosted public demo backed by Postgres plus a richer local Docker/kind/ArgoCD/Gatekeeper workflow.
- Azure connector lite validates Entra ID/GitHub OIDC, Azure Storage Terraform state, Resource Graph reads, Cost Management reads, and Terraform plan without running AKS.
- AI GitLab deployment generator uses a Groq/OpenAI-compatible intake flow to produce Terraform and GitLab CI pipelines for Azure Resource Group, Storage Account, and Linux VM requests.

## Architecture

```mermaid
flowchart LR
  UI[Next.js Portal] --> API[FastAPI REST API]
  API --> DB[(SQLite local or Postgres hosted)]
  API --> GEN[File Generators]
  GEN --> TF[Terraform tfvars]
  GEN --> HELM[Helm values]
  GEN --> ARGO[ArgoCD Application YAML]
  ARGO --> KIND[kind Kubernetes]
  KIND --> GK[OPA Gatekeeper]
  API --> POLICY[Conftest Policy Checks]
  API --> DRIFT[Drift Detection]
  API --> COST[Cost Reports]
```

## Screenshots

The Mission Control dashboard, with workload launch control and live platform stats:

![Dashboard: cloud workload launch control with live stats](docs/screenshots/dashboard.png)

Platform Requests: onboarded workloads with generated artifacts, policy pass/fail status, environment, and cost:

![Workloads: platform requests with policy status and cost](docs/screenshots/workloads.png)

The FinOps Briefing Room, showing monthly cost exposure and per-workload cost distribution:

![FinOps: monthly exposure and workload cost distribution](docs/screenshots/finops.png)

## Tech Stack

- Frontend: Next.js App Router, TypeScript, Tailwind CSS, shadcn-style components, lucide-react, Recharts
- Backend: FastAPI, SQLite/Postgres, SQLAlchemy, Pydantic
- Local infrastructure: Docker Compose, kind, ArgoCD, OPA Gatekeeper, Conftest
- Infrastructure as Code: Azure-ready Terraform modules and dev/prod environments
- Delivery: GitOps manifests, ArgoCD Application generation, GitHub Actions, GitLab CI generation, Vercel
- AI/automation: Groq/OpenAI-compatible API, GitLab repository API, Azure CLI/OIDC connector

## Free Local Demo Setup

```bash
cp .env.example .env
docker compose up --build
```

If Docker is not installed, run the app natively in two terminals:

```bash
cd backend
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --reload --port 8000
```

```bash
cd frontend
npm install
npm run dev
```

In another terminal, optional local cluster demo:

```bash
./scripts/create-kind-cluster.sh
./scripts/install-argocd.sh
./scripts/install-gatekeeper.sh
```

Open `http://localhost:3000`.

## Public Deployment

The project is deployed publicly while preserving the richer local infrastructure demo:

- Frontend: Vercel free tier
- Backend: FastAPI on Vercel Python serverless functions
- Database: Neon free Postgres
- Domain: `platformcontrolroom.com`
- Local-only controls: kind, ArgoCD, Gatekeeper, and live kubectl drift checks

Hosted visitors can create workloads, persist them in Postgres, view generated artifacts, run policy checks, trigger demo state changes, and generate cost reports. Local-only pages use a Hosted Demo Mode message when cluster tooling such as `kubectl`, kind, ArgoCD, or Gatekeeper is unavailable.

See `docs/free-public-deployment.md`.

## Azure Connector Lite

The project includes a safe Azure connector that proves the missing live-cloud layer without running AKS or paid compute. It creates an Entra ID app registration, GitHub OIDC federated credential, a low-cost Azure Storage backend for Terraform state, and a manual GitHub Actions workflow that runs a real Terraform plan against Azure.

See `docs/azure-connector-lite.md`.

## AI GitLab Deployment Generator

The `AI Azure Deployments` page lets a user choose what they want deployed, answer follow-up questions, generate Terraform plus `.gitlab-ci.yml`, and push the generated pipeline to a dedicated GitLab deployment repository when `GITLAB_TOKEN` and `GITLAB_PROJECT_ID` are configured.

See `docs/ai-gitlab-deployments.md`.

## Local Demo Flow

1. Create a workload request in the portal.
2. Confirm the backend saved it to SQLite.
3. Review generated Terraform tfvars, Helm values, ArgoCD Application YAML, and Kubernetes manifests.
4. Run policy validation and compare good vs bad workloads.
5. Deploy the sample workload to kind.
6. View local ArgoCD and Kubernetes status.
7. Trigger demo drift and run drift detection.
8. Generate a markdown cost governance report.

## Demo Walkthrough

1. Open Mission Control and explain the topology: portal, API, database, policy, GitOps, cluster, cost.
2. Click `Advance demo` to show activity changing from backend state.
3. Open `Workloads`, select `public-portal-prod`, and explain why public access in prod fails policy.
4. Open generated artifacts and show Terraform tfvars, Helm values, ArgoCD YAML, and Kubernetes manifests.
5. Open `Cost Governance` and generate the markdown report.
6. Explain the split: hosted demo proves the product works publicly; local kind/ArgoCD/Gatekeeper proves the infrastructure engineering depth.

## Optional Azure Deployment Warning

Azure deployment is optional and not required for the default demo. The Terraform modules are Azure-ready, but real `terraform apply` requires your own Azure subscription, credentials, backend state design, security review, and cost approval.

## How Workload Onboarding Works

The frontend sends workload configuration to FastAPI. The backend stores the request in SQLite locally or Postgres publicly, generates platform files, validates policy, calculates costs, records activity, and returns generated content to the UI.

## Policy-As-Code

Conftest checks generated manifests and Terraform-like inputs before deployment. Gatekeeper policies can be installed into the local kind cluster to enforce Kubernetes admission controls.

## GitOps

Platform Control Room generates ArgoCD Application YAML and desired Kubernetes manifests under `gitops/`. ArgoCD can sync those manifests into the local kind cluster.

## Drift Detection

The drift detector compares desired manifests against live `kubectl` output and reports missing deployments, manual replica changes, changed image tags, and missing labels.

## Cost Governance

Cost estimates are calculated from real workload configuration: replicas, environment, public access, selected services, and data classification. Reports are written to `reports/`.

## Security Design Decisions

- No hardcoded secrets
- No real subscription IDs
- `.env.example` only
- Local SQLite by default
- Public access is policy checked
- Owner, environment, and cost-center labels are mandatory
- Sensitive data classifications recommend Key Vault


### Replica recovery lab

The [Go operator](operator/) polls one namespace every two seconds and restores a
Deployment's minimum replica count via kubectl. Opt in with the annotation
`platformcontrolroom.com/min-replicas: "1"` through `"5"`. It ignores deleting
objects, never scales down and retries version conflicts after rereading state.
Use only on dedicated lab resources without autoscalers. It runs outside the hosted
demo. Set WATCH_NAMESPACE and use a kubectl identity limited to list/get/patch on
Deployments there. Remove the annotation before intentionally scaling to zero.

Run the Recovery benchmark workflow on GitHub or create an isolated kind cluster
named recovery-lab with its own kubeconfig. In operator, run
`go test main.go main_test.go && go build -o controller main.go && bash benchmark.sh`.
Delete the disposable cluster afterward.

| Environment | Create to rollout | Five scale-to-zero requests through restored rollout (ms) | Median |
|---|---:|---|---:|
| [GitHub Actions](https://github.com/ryana79/platform-control-room/actions/runs/50542057817) | 2.963 s | 1954, 3014, 1990, 2032, 1977 | 1.990 s |
| Local Docker, kind v0.30.0 | 6.992 s | 5835, 7411, 3850, 3005, 4714 | 4.714 s |

The clock includes CLI overhead. The sample is one nginx replica, excluding
cluster creation. These timings measure Kubernetes rollout status, not user-visible
downtime or application-level readiness. Neither test provisioned a cloud cluster.
