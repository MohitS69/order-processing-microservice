# Kubernetes + Microservices — Deployment & Operations Decision Trees

> Grounded in the three books in `books/`:
> - **MK** — *Mastering Kubernetes, 3rd ed.* (ch. 2–16)
> - **EG** — *Kubernetes and Docker – An Enterprise Guide* (ch. 4–14)
> - **GO** — *Implementing GitOps with Kubernetes* (ch. 1–14)
>
> Legend: `✅` recommended default · `⚠️` use with care · `❌` anti-pattern for production

---

## 0. Start here: choose the environment and operating model

```text
Need to run a workload
│
├── Local developer loop?
│   ├── One service + unit tests → run Go binary directly
│   ├── Full stack on one machine → Docker Compose (dependencies only)
│   └── Cluster parity needed → Tilt + local registry + dev overlay ✅
│       └── Alternative: Kind / Rancher Desktop / minikube (EG ch. 4)
│
├── Shared dev / staging cluster?
│   ├── Namespace per app/environment
│   ├── GitOps-managed configs (Argo CD / Flux) ✅
│   └── Tilt or image-update automation for inner loop
│
└── Production?
    ├── Managed Kubernetes available → EKS / GKE / AKS / OpenShift (GO ch. 8–9; EG ch. 14)
    ├── On-prem / bare metal → kubeadm / kOps / Kubespray / Rancher (MK ch. 2)
    │   ├── HA control plane: 3+ control-plane/etcd nodes (MK ch. 3)
    │   ├── CNI with NetworkPolicy: Calico / Cilium (MK ch. 10)
    │   ├── MetalLB for LoadBalancer services (EG ch. 6)
    │   └── ExternalDNS for DNS automation (EG ch. 6)
    └── Edge / small footprint → k3s/k3d (still add backups + policy)
```

**Good practice:** same manifest shape and release process across environments; environment differences only in overlays/values.
**Bad practice:** developing against production, copying dev shortcuts (single-replica infra, `emptyDir`, `:latest`) into prod, manual `kubectl apply` from laptops.

---

## 1. Cluster topology and reliability

```text
Availability target
│
├── Dev / disposable → single-node cluster, ephemeral storage ✅
│   └── Infra as single-replica Deployments + emptyDir (Kafka, Mongo, LGTM) ✅ only dev
│
└── Production
    ├── Control plane HA: 3+ etcd/control-plane nodes, separate workers (MK ch. 3)
    ├── Multi-AZ / node spread → topologySpreadConstraints + PodDisruptionBudgets
    ├── Multi-region / multi-cluster → GitOps per cluster
    │   ├── Argo CD: Applications + App-of-Apps + ApplicationSets
    │   └── Flux: GitRepository + Kustomization/HelmRelease per cluster (GO ch. 4–6)
    └── DR readiness → etcd snapshot + Velero + database-native backups + restore drills
```

**Good:** define SLOs/RTO/RPO before choosing HA topology; test node drain/upgrade; use PDBs on workloads.
**Bad:** single-node prod cluster; no PDB; assuming Kubernetes replicas replace database replication/backups; no restore test.

---

## 2. Workload object selection

```text
What kind of process is this?
│
├── Stateless HTTP/gRPC service → Deployment + Service ✅
│   └── auth-service, order-service, inventory-service, payment-service, delivery-service
├── Stateful service (DB, broker, quorum) → StatefulSet + PVC or managed service (MK ch. 7)
│   ├── Self-managed database → Operator (e.g. CloudNativePG / Percona / Strimzi for Kafka)
│   └── Managed service preferred in prod (RDS/Cloud SQL/MSK/Confluent)
├── One-off migration/init → Job
├── Scheduled work → CronJob
├── Node-level agent → DaemonSet (CNI, Falco, node-exporter)
├── Event-driven / scale-to-zero → Knative / KEDA-scaled Deployment (MK ch. 12; GO ch. 12)
└── Local utility script → never a long-running Deployment
```

**Good:** one concern per deployment; graceful shutdown; readiness/liveness/startup probes; immutable images pinned by digest.
**Bad:** stateful DB as a single-replica Deployment; liveness probe on every route; no readiness gate; fat containers running multiple services.

---

## 3. Packaging and configuration

```text
How much parameterization is needed?
│
├── Small/medium env diff → Kustomize overlays (base + dev + prod) ✅
│   └── This repo uses k8s/base + k8s/overlays/{dev,prod}
├── Complex templating / reusable components → Helm charts (MK ch. 9; GO ch. 4)
│   └── Helm + Kustomize post-renderer if both are needed
├── GitOps-native config → Kustomize or HelmRelease via Flux/Argo CD (GO ch. 4)
└── No parameterization → plain YAML in Git (still PR-reviewed)
```

Config vs secret decisions:

```text
Data type
│
├── Non-secret config → ConfigMap mounted as config.yaml (✅ current services)
│   └── Per-env overlays generate different ConfigMaps; rollout on hash change
├── Secret (passwords, private keys, tokens)
│   ├── GitOps baseline → Sealed Secrets or SOPS-encrypted files in Git (GO ch. 13)
│   ├── External manager available → External Secrets Operator + Vault/AWS SM/GCP SM/Azure KV (GO ch. 13)
│   └── Bootstrap only → short-lived Kubernetes Secret, RBAC-restricted, rotated
└── Image defaults → bake safe non-secret defaults; override only per env
```

**Good:** config is versioned and reviewed; secrets never plaintext in Git/ConfigMap; rotate credentials; immutable config rollouts.
**Bad:** committing Mongo URI/passwords/private keys in plaintext; `kubectl edit` in cluster (drift); env-specific hotfixes outside Git; mutating ConfigMaps without rollout.

---

## 4. Release strategy

```text
Risk of change
│
├── Low risk, backward compatible → RollingUpdate ✅
│   └── maxUnavailable: 0, maxSurge: 1; readiness gates (already in base manifests)
├── Need instant cutover or parallel full environment → Blue/Green (MK ch. 8)
│   ├── Argo Rollouts / Flagger
│   └── Requires double capacity during switch
├── Need gradual traffic validation with metrics → Canary (MK ch. 8)
│   ├── Argo Rollouts or Flagger
│   └── Traffic split via Ingress controller / Istio / Linkerd
├── Database schema change → expand/contract migrations
│   ├── Step 1: add nullable column / dual-write
│   ├── Step 2: deploy app compatible both ways
│   └── Step 3: backfill + remove old after soak (never drop in same release)
└── Config-only change → GitOps rollout + checksum/restart trigger
```

**Good:** automated rollback triggers (error rate/latency), smoke tests, feature flags, progressive delivery for critical services.
**Bad:** rollback by re-tagging mutable `latest`; no readiness gates; canary without metrics; coupling destructive DB migration to app deploy.

---

## 5. CI/CD and GitOps

```text
How do changes reach the cluster?
│
├── CI pipeline (build/test/scan) → GitHub Actions / GitLab CI / Tekton (EG ch. 14; GO ch. 4/11)
│   ├── lint + tests + contract tests (Pact)
│   ├── build immutable image → push local registry (dev) or artifact registry (prod)
│   ├── vulnerability scan → Trivy (GO ch. 13)
│   └── provenance/SBOM/signing (optional advanced)
│
├── CD controller (cluster pulls desired state)
│   ├── Argo CD ✅
│   │   ├── UI, app-of-apps, ApplicationSets
│   │   ├── compare/drift detection
│   │   └── native multi-tenancy via Projects (GO ch. 4–6)
│   └── Flux CD ✅
│       ├── GitRepository + Kustomization/HelmRelease
│       ├── pairs well with Terraform/Crossplane infra (GO ch. 10)
│       └── multi-cluster bootstrap/overlays
│
└── Progressive delivery
    ├── Argo Rollouts (AnalysisTemplate, canary/blue-green)
    └── Flagger (Istio/Linkerd/Ingress metric analysis)
```

**Good:** CI produces artifacts only; CD reconciles desired state from Git; separate app repo from platform/infra repo; PR review + approval for prod; drift alerts.
**Bad:** CI with cluster-admin kubeconfig applying to prod; long-lived admin credentials; deploying from a laptop; manual image tag edits in the cluster; mutable tags (`latest`) in production.

---

## 6. Networking, Ingress, and Load Balancing

```text
Traffic entry
│
├── External HTTP(S)
│   ├── Ingress controller → NGINX Ingress / Traefik / HAProxy (EG ch. 6)
│   ├── Newer Gateway API option for multi-team HTTP routing
│   └── TLS automation → cert-manager + Let's Encrypt/internal CA ✅
├── External TCP/UDP
│   ├── Cloud environment → managed LoadBalancer Service
│   └── Bare metal / local → MetalLB (EG ch. 6)
├── DNS automation → ExternalDNS (EG ch. 6)
├── Internal service-to-service
│   ├── Service ClusterIP DNS (service.namespace.svc)
│   ├── NetworkPolicies for allowed paths
│   └── Service mesh only if mTLS/L7 traffic policy needed (see §8)
└── Local dev → Tilt port-forward / kubectl port-forward (✅ current Tiltfile)
```

**Good:** default-deny NetworkPolicies with explicit allow rules (DNS, app→DB/Kafka, ingress→app); TLS everywhere including internal where required; resource limits on ingress; rate limiting/WAF at edge.
**Bad:** NodePort exposed in production; `0.0.0.0/0` egress/ingress rules; no NetworkPolicy; cross-namespace wildcard access; services bypassing ingress/auth.

---

## 7. CNI and network policy

```text
Cluster CNI
│
├── Simple / okay with no L3-L7 policy → Flannel ⚠️ (often add Calico for policy)
├── Need NetworkPolicy + mature ecosystem → Calico ✅
├── Need eBPF performance/observability/L7 → Cilium (MK ch. 10)
├── Legacy mixed environments → Weave Net (check maintenance)
└── Require mTLS/L7 → mesh over CNI (Istio/Linkerd)
```

**Good:** NetworkPolicy from day one; separate namespaces; explicit DNS egress; monitor dropped packets.
**Bad:** assuming pod IPs are stable; hardcoding pod IPs; disabling network policy for debugging and leaving it disabled.

---

## 8. Service mesh

```text
Do you need mesh capabilities?
│
├── Need app-level retries/timeouts/tracing only
│   └── No mesh; use client libraries + OpenTelemetry + ingress ✅
├── Need mTLS, retries, timeouts, per-route metrics with low overhead
│   └── Linkerd 2 ✅ (MK ch. 14; GO ch. 12)
├── Need rich L7 policies, authorization, traffic shifting, plugin ecosystem
│   └── Istio + Kiali visualization (MK ch. 14)
├── Multi-platform/multi-mesh or VM+mesh
│   └── Kuma (MK ch. 14)
└── Unsure
    └── Delay mesh; first add TLS, ingress, observability, and resilience libraries
```

**Good:** start with metrics/traces/probes; mesh for cross-cutting mTLS/L7; rollout sidecars gradually; pin mesh version and upgrade via GitOps.
**Bad:** adopting mesh before basic observability; debugging with mesh retries hiding app bugs; mixing multiple meshes without ownership; ignoring sidecar resource overhead.

---

## 9. Security and policy

```text
Security controls
│
├── Cluster identity → OIDC SSO provider (Dex / OpenUnison / Keycloak / enterprise IdP) ✅
│   └── Short-lived tokens, groups mapped to RBAC (EG ch. 7)
├── Authorization → RBAC least privilege, namespaced ServiceAccounts (EG ch. 8)
│   └── AutomountServiceAccountToken: false for app pods ✅
├── Workload hardening
│   ├── Pod Security Standards: restricted (replace legacy PSP) (EG ch. 10)
│   ├── runAsNonRoot, read-only rootfs, drop ALL capabilities ✅
│   └── seccomp RuntimeDefault ✅
├── Admission policy
│   ├── Kyverno → Kubernetes-native policy-as-code in GitOps ✅ (GO ch. 13)
│   └── OPA Gatekeeper → mature constraint framework (EG ch. 11; GO ch. 13)
├── Runtime security → Falco DaemonSet + alerts to Alertmanager/Loki (EG ch. 12; GO ch. 13)
├── Supply chain → Trivy scan in CI, no plaintext secrets, immutable digests, signed images
└── Auditing → Kubernetes audit log + Falco events to central logging/SIEM (EG ch. 8/12)
```

**Good:** default-deny + explicit allow; regular image scanning; policy-as-code; break-glass procedure with audit; secrets encrypted/externalized.
**Bad:** cluster-admin in CI; privileged containers; hostPath/hostNetwork casually; plaintext Secrets in Git; no audit log; shared shared-secret across environments; unrotated credentials.

---

## 10. Observability

```text
Signal needed
│
├── Metrics
│   ├── App/service metrics → OpenTelemetry SDK (operation-level) → Alloy/OTel Collector → Prometheus/Mimir ✅
│   ├── Cluster/node metrics → kube-state-metrics + node-exporter
│   └── Dashboards + alerts → Grafana + Alertmanager rules (MK ch. 13)
├── Logs
│   ├── Structured logs (slog JSON) → stdout → Alloy/OTel Collector → Loki ✅
│   └── Runtime/Falco events → same pipeline or SIEM
├── Traces
│   ├── OpenTelemetry traces with W3C traceparent → Alloy/Collector → Tempo/Jaeger ✅
│   ├── Context propagation over HTTP/gRPC/Kafka (already implemented)
│   └── Sampling per environment; tail/head sampling for cost
├── SLOs / alerting
│   ├── User-facing SLOs (availability/latency/error rate)
│   ├── Saga/business signals (orders failed, compensation count)
│   └── Alert on symptoms; runbooks; avoid alert storms
└── Service mesh/network view (if mesh) → Kiali/Linkerd Viz
```

**Good:** OpenTelemetry semantic conventions; bounded attribute cardinality; trace ID in logs; SLO-based alerts; dashboards for health/order-saga/dependencies.
**Bad:** `order_id`/`user_id` as metric labels; logging tokens/passwords/bodies; tracing every internal helper/DTO conversion; no alerts (dashboards only); sampling away errors.

---

## 11. Scaling and capacity

```text
What signals capacity pressure?
│
├── CPU/memory → HPA based on utilization ✅
│   └── Requires requests/limits set and stable startup/readiness
├── Queue/Kafka lag/event backlog → KEDA (scale workers on lag) ✅
├── Memory/CPU right-sizing (not scaling) → VPA recommend mode first
├── Cluster capacity → Cluster Autoscaler (cloud) / Karpenter / node pools (on-prem)
├── Burst traffic → pre-scale min replicas + HPA + PDB
└── Stateful components → manual/operator-managed scaling with replication/quorum care
```

**Good:** load test before tuning; set requests/limits; PDB; anti-affinity/topology spread for replicas; autoscale workers on queue lag (Kafka).
**Bad:** HPA without resource requests; scaling DB pods naively; no max replicas; cold-start with long readiness; consumer groups missing when scaling delivery consumers.

---

## 12. State, storage, and databases

```text
Does this component own durable state?
│
├── No → stateless Deployment; no PVC ✅
├── Dev-only infra (Kafka/Mongo/LGTM) → single replica Deployment + emptyDir ✅ ONLY dev
├── Production database/broker
│   ├── Managed cloud service (RDS/Cloud SQL/MSK/Confluent) → preferred ✅
│   └── Self-managed on K8s → Operator + StatefulSet + CSI storage class (MK ch. 6/7; Rook/Ceph/Longhorn)
├── Shared filesystem → RWX storage class (NFS/CephFS/Azure Files) only when required
└── Storage durability question
    ├── Replication → simple, lower storage efficiency, faster reads/writes
    └── Erasure coding → higher durability, lower overhead, more compute (see also storage books)
```

**Good:** databases external to app cluster when possible; backups external to PV; define storage class performance/IOPS; test failover; migrate with Jobs/expand-contract.
**Bad:** production DB on single-replica Deployment + emptyDir; assuming PV snapshots alone are backups; running stateful queues on ephemeral volumes; no data retention lifecycle.

---

## 13. Backup, restore, and disaster recovery

```text
What must survive a cluster/PV loss?
│
├── GitOps manifests/config → Git is source of truth; backup Git/credentials too
├── Kubernetes objects + PVs → Velero schedules + restore drills (EG ch. 13)
├── Databases → native backup (PITR/logical/physical); test restore
├── Secrets → external secret store or encrypted backup; rotation procedure
└── DR site/cluster → IaC + GitOps bootstrap + restore runbook; RPO/RTO tested
```

**Good:** automated schedules, retention policy, immutable/offsite copies, restore drills, documented RTO/RPO, alerts on backup failure.
**Bad:** no restore test; backing up only etcd; storing backups on same cluster storage; secrets only in cluster Secret.

---

## 14. Messaging / event-driven microservices

```text
Need async communication?
│
├── No → synchronous HTTP/gRPC with timeouts, retries+jitter, circuit breakers
├── Yes
│   ├── Dev → single-broker Kafka Deployment + emptyDir ✅ (current dev overlay)
│   ├── Prod managed → MSK / Confluent Cloud / Redpanda Cloud
│   ├── Prod self-managed → Strimzi Kafka Operator + StatefulSets + PVC + monitoring
│   └── Consumer scaling → consumer groups + KEDA lag scaling; idempotent handlers
└── Reliability pattern
    ├── Outbox / saga / compensation (already in order-service)
    ├── DLQ/retry topics + alerting
    └── Trace propagation via message headers (kotel/OTel)
```

**Good:** explicit schemas/compatibility, idempotency keys, retry/DLQ, consumer groups, lag dashboards/alerts.
**Bad:** single Kafka broker in prod; producer/consumer without trace propagation; unbounded retry without DLQ; no schema evolution strategy.

---

## 15. Multitenancy and scale

```text
How many teams/apps share the cluster?
│
├── One team, few services → namespace per environment/app + RBAC + ResourceQuota ✅
├── Multiple teams
│   ├── Namespace-per-team + quotas/limit ranges + NetworkPolicies + Argo CD Projects (GO ch. 5)
│   ├── Policy-as-code for namespace standards (Kyverno)
│   └── Soft multitenancy by default; strong isolation → cluster-per-tenant/vCluster/OpenShift projects
└── Multiple clusters
    └── Fleet management: Argo CD ApplicationSets / Flux / Rancher / Cluster API / Crossplane
```

**Good:** quotas, LimitRanges, RBAC scoped to namespace, default-deny network, tenant ownership labels.
**Bad:** everything in `default` namespace; one shared ServiceAccount; cluster-wide admin for teams; unbounded resource consumption.

---

## 16. Cost / FinOps

```text
Cost control questions
│
├── Are requests/limits right-sized? → VPA recommendations + load data
├── Is spend visible? → OpenCost / Kubecost + labels (team/env/app) (GO ch. 14)
├── Can idle environments scale down? → dev clusters scheduled off; HPA/KEDA min replicas tuned
├── Can non-critical workloads use spot/preemptible? → yes with PDB + disruption handling
└── Storage lifecycle → retention, snapshot cleanup, log retention
```

**Good:** namespace/team labels, chargeback/showback, budgets/alerts, right-sizing reviews.
**Bad:** overprovisioned requests/limits, zombie dev clusters, no cost attribution, over-retention of logs/traces.

---

## 17. New services/components to add (recommended next)

| Priority | Component | Category | Why / when to use | Notes from books |
|---|---|---|---|---|
| P0 | **cert-manager** | TLS | Automate ingress/mesh/webhook certs; Let's Encrypt or internal CA | GO ch. 13 |
| P0 | **Ingress controller** (NGINX / Traefik) | Edge routing | External HTTP routing, TLS termination, rate limits | EG ch. 6 |
| P0 | **Argo CD or Flux CD** | GitOps CD | Declarative cluster sync, drift detection, rollback via Git | GO ch. 4–6 |
| P0 | **External Secrets Operator / Sealed Secrets / SOPS** | Secrets | Remove plaintext secrets from Git/ConfigMaps | GO ch. 13 |
| P0 | **Trivy** | Supply chain | Scan images/config/IaC in CI before push | GO ch. 13 |
| P0 | **Kyverno** (or OPA Gatekeeper) | Admission policy | Enforce labels, probes, resources, non-root, no `latest` | GO ch. 13; EG ch. 11 |
| P1 | **Falco** | Runtime security | Detect suspicious syscalls/container behavior | EG ch. 12; GO ch. 13 |
| P1 | **Velero** | Backup/DR | Namespace/PV backup + restore drills | EG ch. 13 |
| P1 | **Argo Rollouts** or **Flagger** | Progressive delivery | Canary/blue-green with metric analysis | MK ch. 8 |
| P1 | **Prometheus + Grafana + Alertmanager** | Metrics/alerts | SLO alerts/dashboards (LGTM already covers observability) | MK ch. 13 |
| P1 | **KEDA** | Event autoscaling | Scale delivery/order workers on Kafka lag | GO ch. 12; MK ch. 3 |
| P1 | **MetalLB + ExternalDNS** | Bare-metal networking | LoadBalancer IPs + DNS automation if not on cloud | EG ch. 6 |
| P2 | **Strimzi** or managed Kafka | Messaging | Production Kafka operator/HA vs dev single broker | — |
| P2 | **CloudNativePG** or managed Postgres | Data | Production Postgres if order-service moves off in-memory repo | MK ch. 7 |
| P2 | **Linkerd 2** / **Istio + Kiali** | Service mesh | Only when mTLS/L7 traffic policy/rich telemetry needed | MK ch. 14 |
| P2 | **OpenCost / Kubecost** | FinOps | Cost visibility/allocation across namespaces/teams | GO ch. 14 |
| P3 | **Backstage** | Developer portal | Service catalog/self-service at larger org scale | GO ch. 13 |
| P3 | **Knative** | Serverless | Scale-to-zero/event-driven endpoints when justified | MK ch. 12 |

---

## 18. Good practices vs bad practices (consolidated)

| Area | Good practice | Bad practice |
|---|---|---|
| Manifests | Kustomize overlays/Helm values in Git; immutable tags/digests | `kubectl edit`, mutable `:latest`, divergent envs |
| Deployments | Readiness/startup/liveness probes, resources, PDB, rolling update | No probes/limits, single replica in prod, no rollback plan |
| Releases | Progressive delivery + metric-based rollback; expand/contract DB migrations | Big-bang DB drops with app deploy, canary without metrics |
| CI/CD | CI builds/scans/pushes; CD GitOps pulls desired state | CI with cluster-admin kubeconfig applying directly to prod |
| Config | ConfigMaps per env; checksum/restart on change | Plaintext secrets in Git/ConfigMaps; manual drift |
| Secrets | External Secrets/Vault/Sealed Secrets/SOPS; least privilege | Committing credentials; shared secrets across envs; unrotated |
| Networking | Ingress + TLS + cert-manager; MetalLB/ExternalDNS; default-deny NetworkPolicy | NodePort in prod; open CIDRs; no network policy |
| Security | Non-root, read-only FS, drop caps, RBAC, OIDC, Falco, admission policy | Cluster-admin CI, privileged pods, root images, no audit |
| Observability | OTel semantic conventions, trace IDs in logs, SLO alerts | High-cardinality IDs as labels, secrets in logs, no alerts |
| State | Managed DB/broker or operators + backups; StatefulSet/PVC | Prod DB/queue as single-replica Deployment + emptyDir |
| DR | Velero + DB backups + scheduled restore drills | Only etcd snapshot, no restore test, backups on same cluster |
| Scaling | Requests/limits + HPA/KEDA + cluster autoscaler + consumer groups | HPA without requests, scaling DB naively, duplicate consumers |
| Multitenancy | Namespace-per-team, quotas, NetworkPolicies, RBAC scoping | Everything in `default`, shared admin ServiceAccount |
| Cost | Labels + OpenCost/Kubecost, right-sizing, dev auto-stop | Overprovisioned limits, zombie dev clusters, no allocation |
| Local dev | Tilt + local registry + dev overlay, same manifests as prod shape | Prod credentials locally, manually built ad-hoc containers |

---

## 19. Current repo mapping (what exists vs what to add next)

```text
Current state (already present)
├── k8s/base + overlays/dev + overlays/prod (Kustomize) ✅
├── Tilt + local registry localhost:5000 (dev workflow) ✅
├── Dev infra single-replica Deployments + emptyDir (Kafka/Mongo/LGTM) ✅ dev-only
├── Prod overlay: app services only + PDB + 2 replicas (no infra) ✅
├── OTel traces/metrics/logs via Alloy → LGTM, stdout in dev ✅
├── OSS instrumentation: otelmongo, kotel, otelpgx wrapper ✅
├── gRPC resilience: Hystrix + backoff/jitter, saga/Temporal, Pact ✅
│
Next additions before production
├── Argo CD/Flux + GitOps repo/overlays per environment
├── cert-manager + ingress controller + TLS
├── External Secrets (Mongo URI, auth signing key material, registry creds)
├── Kyverno policies: required probes/resources/non-root/pinned images
├── Trivy scan in CI; Falco runtime alerts; Velero backup/restore test
├── Alertmanager rules + SLO dashboards (LGTM stack)
├── KEDA/HPA tuning; PodDisruptionBudgets (prod already has PDB)
└── Managed Kafka/Postgres or Strimzi/CloudNativePG for production state
```

**Important repo caveats:**
- Dev overlay intentionally uses single-replica infra + `emptyDir`; do not reuse for production.
- Prod overlay currently points to `localhost:5000/<service>:prod`; replace with real registry/immutable digests and real external endpoints/secrets.
- Order-service currently uses in-memory repo; before real production scale, move to Postgres (`otelpgx` instrumentation wrapper is ready in `shared/telemetry/postgres`).
- Delivery-service currently has a single consumer; add a consumer group before scaling replicas.

---

## 20. Production LGTM (Loki, Grafana, Tempo, Mimir) — best way to deploy

**Book coverage:** The books do **not** describe "LGTM" as a single stack.
- **MK ch. 13** covers Prometheus, Alertmanager, Grafana, Jaeger, EFK, and mentions Loki; **ch. 14** covers mesh observability (Kiali/Istio/Linkerd).
- **GO ch. 12** covers observability with GitOps: OpenTelemetry, Prometheus/Grafana, Linkerd tracing, Uptime Kuma, alerting strategies, scaling observability, and organizational practices; **ch. 14** covers cost/FinOps.
- **EG ch. 12** covers Falco + EFK/Kibana; not LGTM.
- Therefore use the books' platform/GitOps/HA/security/cost principles and apply Grafana Labs' distributed chart patterns to LGTM.

```text
Where should production LGTM run?
│
├── Small team / low operational capacity
│   ├── Managed observability (Grafana Cloud or managed Prometheus/Loki/Tempo) ✅ best TCO
│   └── Keep only Alloy/OpenTelemetry Collector in-cluster → OTLP/remote_write to backend
│
├── Compliance/data residency requires self-hosting
│   └── Dedicated observability cluster + GitOps (Argo CD or Flux) ✅
│       ├── Why: telemetry surge must not starve business workloads (GO ch. 12 scaling observability)
│       ├── Backends backed by S3-compatible object storage (versioning + lifecycle + cross-region copy)
│       └── Separate node pools for ingest/query/compaction; topology spread + PDBs
│
└── Tiny single cluster
    ├── Acceptable only with PVC/object storage + backups + resource limits
    └── Never copy the dev single-replica + emptyDir LGTM manifests into prod
```

### Component deployment guidance

```text
Collection layer
│
└── Tiered Alloy / OpenTelemetry Collector ✅
    ├── Agent tier (DaemonSet): node/host metrics, container logs, local OTLP receivers
    ├── Gateway tier (Deployment, HPA + PDB): OTLP batching, memory limiter, tail sampling,
    │   redaction/PII scrubbing, fan-out, retry queues
    └── Apps → gateway, never apps → many backends directly
```

```text
Metrics: Mimir
│
├── Production mode: distributed/microservices components behind a gateway/auth proxy
├── Object storage backend (S3/GCS/Azure Blob/MinIO) with replication ✅
├── Ingestion from Alloy/Prometheus remote_write; per-tenant limits + cardinality caps
├── Compactor retention + block upload; query-frontend + cache for heavy queries
└── Alerting: Alertmanager HA or Grafana Alerting, rules managed in Git
```

```text
Logs: Loki
│
├── Distributed or simple-scalable mode; object storage (never container-local disks) ✅
├── Separate ingest/query/compactor; schema + retention + per-tenant limits
├── Compactor + query frontend/cache; auth gateway for multi-tenancy
└── Log pipeline: filter/drop debug noise and PII before storage
```

```text
Traces: Tempo
│
├── Distributed mode (distributor/ingester/querier/compactor) + object storage ✅
├── OTLP from gateway; tracing context propagated through HTTP/gRPC/Kafka ✅
├── Tail sampling at collector/gateway to control volume/cost
└── Optional metrics-generator → remote_write to Mimir (service graphs/span metrics)
```

```text
Grafana + alerting
│
├── Stateless HA Grafana replicas (>= 2) behind ingress + TLS + OIDC ✅
├── External HA Postgres for Grafana state/alerts (not SQLite/local disk) ✅
├── Datasources/dashboards/alert rules provisioned from Git (Grafana Operator/ConfigMaps)
└── Synthetic external watchdog (Uptime Kuma/blackbox exporter) outside the cluster
```

### Production practices
- **GitOps everything:** collect Alloy config, Grafana dashboards/datasources, alert rules, Mimir/Loki/Tempo Helm values in Git; deploy via Argo CD/Flux (GO ch. 4, 12).
- **Use official distributed Helm charts/operators** (Grafana charts) with per-environment overlays; pin versions; no ad-hoc `helm upgrade` in prod.
- **Object storage is the source of durability:** Mimir/Loki/Tempo blocks/chunks/indexes in object storage with versioning, encryption, lifecycle, replication; local SSD/PVC only for WAL/cache.
- **HA:** 3 AZs/anti-affinity/topology spread, replication factor 3, PDBs, multi-replica query/ingest where supported, backup Grafana Postgres; test restore/DR.
- **Security/tenancy:** mTLS/internal TLS, OIDC + RBAC for Grafana, per-tenant auth gateway and quotas, NetworkPolicies, External Secrets/Vault for credentials, PII redaction, no secrets/tokens in logs.
- **Cardinality/cost:** bounded metric labels (no order/user IDs), per-tenant cardinality limits, tail sampling, log filtering, retention tiers, recording rules/downsampling, monitor the observability stack itself, OpenCost/Kubecost attribution (GO ch. 14).
- **Alerting:** SLO/symptom alerts (latency, error rate, saga failures, compensation failures, Kafka lag), Alertmanager HA, runbooks, ownership labels; avoid alerting on every pod or CPU blip.
- **Scaling:** gateway HPA/KEDA, ingest backpressure, query limits/timeouts, separate read/write paths, capacity plan for log/trace spikes.

**For this repo:** keep the current single-replica LGTM manifests in `overlays/dev` only. For prod, either point the apps' OTLP endpoint to a managed endpoint or add a separate production observability cluster/overlay with distributed charts + object storage; the prod overlay currently leaves `exporter_otlp_endpoint` empty on purpose until that backend exists.
