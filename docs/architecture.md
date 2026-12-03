# Mimari

## Bileşenler

| Katman | Bileşen | Görev |
|---|---|---|
| Cluster | k3s (tek node) | Kubernetes API, containerd, ServiceLB |
| GitOps | Argo CD | Repo'yu izler, `Application`/`ApplicationSet` ile cluster'ı senkronlar |
| Progressive delivery | Argo Rollouts | Canary adımları, Prometheus analizi, otomatik abort |
| Ingress | ingress-nginx | Host tabanlı yönlendirme, canary traffic routing |
| Metrics | kube-prometheus-stack | Prometheus + Grafana + ServiceMonitor |
| CI | GitHub Actions | Test, imaj build/push (GHCR), values güncelleme |
| Registry | GHCR | `ghcr.io/omeraltintas/demo-app` |

## Akış

```mermaid
flowchart LR
  dev[Developer] -->|push| repo[(GitHub repo)]
  repo -->|Actions| ci[CI: test + build]
  ci -->|push image| ghcr[(GHCR)]
  ci -->|PR: bump dev tag| repo
  repo -->|poll 60s| argo[Argo CD]
  argo -->|sync| devns[ns: dev\nDeployment]
  argo -->|sync| stgns[ns: staging\nRollout canary]
  argo -->|sync| prdns[ns: prod\nRollout canary]
  stgns --> prom[(Prometheus)]
  prdns --> prom
  prom -->|analysis| argo
```

## Sync dalgaları

`platform/apps` altındaki uygulamalar `sync-wave` ile sıralanır:

| Wave | Uygulama | Neden |
|---|---|---|
| -10 | argo-rollouts | `Rollout` CRD'si uygulamalardan önce hazır olmalı |
| 0 | ingress-nginx, monitoring | Trafik ve metrik altyapısı |
| 10 | demo-apps (ApplicationSet) | CRD'ler ve Prometheus hazırken deploy edilir |

## Ortam stratejisi

| Ortam | Workload | Trafik | Analiz |
|---|---|---|---|
| dev | `Deployment` | Ingress → Service | Yok (hızlı geri bildirim) |
| staging | `Rollout` | NGINX canary (10→50→100) | success-rate + p95 |
| prod | `Rollout` | NGINX canary (5→25→50→100) | success-rate + p95 |

Dev'de düz `Deployment` kullanılması bilinçli bir tercih: hızlı iterasyon için canary maliyeti gereksiz. Staging ve prod'da aynı chart, `strategy.type=rollout` ile canary üretir.

## Neden ApplicationSet?

`environments/*` klasörlerini `git` directory generator ile tarar. Yeni bir ortam eklemek için klasör + values dosyası yeterlidir; Argo CD'ye elle `Application` eklenmez. Bu, "environment as data" yaklaşımıdır.

## Drift ve self-heal

Tüm uygulamalarda `syncPolicy.automated.selfHeal: true` açıktır. Cluster'da elle yapılan bir değişiklik (örn. `kubectl scale`) bir sonraki reconciliation'da (60 sn) geri alınır ve Argo CD UI'da `OutOfSync → Synced` geçişi görülür.
