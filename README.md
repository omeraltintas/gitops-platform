# GitOps Kubernetes Platform

k3s üzerinde **Argo CD + Argo Rollouts + Helm** ile çalışan, uçtan uca GitOps akışını gösteren bir platform projesi.

Bu repo; bir uygulamanın imajının otomatik güncellenmesini, ortamlar arası PR tabanlı terfisini, başarısız canary'de otomatik rollback'i ve cluster'daki manuel değişikliklerin (drift) tespit edilip geri alınmasını tek bir yerde gösterir.

## Mimari

```text
                    ┌──────────────────────────────┐
                    │        GitHub Repo           │
                    │  apps/ charts/ environments/ │
                    │  platform/ .github/          │
                    └──────────────┬───────────────┘
                                   │ git poll / webhook
                    ┌──────────────▼───────────────┐
                    │          Argo CD             │
                    │  ApplicationSet (dev/stg/prd)│
                    │  drift + self-heal           │
                    └──────┬───────────────┬───────┘
                           │ sync          │ sync
                 ┌─────────▼──────┐  ┌─────▼──────────┐
                 │ ns: dev        │  │ ns: staging    │
                 │ Deployment     │  │ Rollout(canary)│
                 └────────────────┘  └───────┬────────┘
                                             │ analysis
                                     ┌───────▼────────┐
                                     │  Prometheus    │
                                     └────────────────┘

CI: GitHub Actions → GHCR → dev values commit
Promotion: PR dev → staging → prod (checks + approval)
```

## Öne çıkan senaryolar

| Senaryo | Mekanizma |
|---|---|
| Image update | CI yeni imajı GHCR'a push eder, `environments/dev/values.yaml` güncellenir, Argo CD sync eder |
| PR tabanlı terfi | `promote.yaml` dev → staging → prod PR'ı açar; prod onay kapısı vardır |
| Otomatik rollback | Argo Rollouts canary + Prometheus analizi; başarısız analizde canary abort edilir |
| Drift detection | Argo CD `OutOfSync` + `selfHeal`; manuel değişiklik otomatik geri alınır |

## Repo yapısı

```text
apps/demo-app/          Go uygulaması (/, /healthz, /version, /metrics)
charts/demo-app/        Helm chart (Deployment veya Rollout)
environments/           dev, staging, prod values dosyaları
platform/               Argo CD bootstrap, ingress, rollouts, monitoring
.github/workflows/      CI, validation, promotion, rollback
scripts/                bootstrap, doctor, diff yardımcıları
docs/                   mimari, runbook, demo script
```

## Ortamlar

| Ortam | Namespace | Sync | Terfi |
|---|---|---|---|
| dev | `dev` | otomatik | CI otomatik günceller |
| staging | `staging` | otomatik | dev → staging PR |
| prod | `prod` | otomatik | staging → prod PR + onay |

## Hızlı bağlantılar

| Ne | Adres |
|---|---|
| Argo CD | https://argocd.192.168.56.20.nip.io |
| Grafana | http://grafana.192.168.56.20.nip.io |
| dev / staging / prod | `http://<ortam>.192.168.56.20.nip.io` |

```bash
export KUBECONFIG=~/.kube/config-gitops
argocd app list
```

## Dokümantasyon

- [Mimari](docs/architecture.md) — bileşenler, sync dalgaları, ortam stratejisi
- [Bootstrap](docs/bootstrap.md) — sıfırdan kurulum adımları
- [Runbook](docs/runbook.md) — erişim, sağlık kontrolü, sorun giderme
- [Demo](docs/demo.md) — dört senaryonun adım adım anlatımı

## Durum

- [x] Proje iskeleti
- [x] k3s + Argo CD bootstrap
- [x] Demo uygulama ve Helm chart
- [x] CI / image update
- [x] PR tabanlı terfi
- [x] Canary + otomatik rollback
- [x] Drift detection
- [x] Dokümantasyon

## Lisans

MIT
