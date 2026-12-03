# Runbook

## Erişim

| Ne | Adres |
|---|---|
| Argo CD | https://argocd.192.168.56.20.nip.io |
| Grafana | http://grafana.192.168.56.20.nip.io |
| Dev | http://dev.192.168.56.20.nip.io |
| Staging | http://staging.192.168.56.20.nip.io |
| Prod | http://prod.192.168.56.20.nip.io |
| SSH | `ssh gitops-lab` (192.168.56.20) |
| Kubeconfig | `~/.kube/config-gitops` |

Argo CD admin şifresi:

```bash
kubectl -n argocd get secret argocd-initial-admin-secret \
  -o jsonpath='{.data.password}' | base64 -d
```

## Sağlık kontrolü

```bash
export KUBECONFIG=~/.kube/config-gitops
kubectl get nodes
kubectl -n argocd get pods
argocd app list
kubectl -n dev,staging,prod get deploy,rollout,pod
```

Beklenen: node `Ready`, Argo CD pod'ları `Running`, üç uygulama `Synced/Healthy`.

## Sık karşılaşılan durumlar

### Uygulama `OutOfSync` ve sync olmuyor

```bash
argocd app get demo-dev --refresh
argocd app diff demo-dev
argocd app sync demo-dev
```

Sebep genelde geçersiz values veya eksik CRD'dir. `kubectl -n argocd logs deploy/argocd-application-controller` çıktısına bak.

### `Rollout` ilerlemiyor

```bash
kubectl argo rollouts -n staging get rollout demo-app
kubectl argo rollouts -n staging get analysisrun
kubectl argo rollouts -n staging describe rollout demo-app
```

- `Progressing` + `paused`: adım beklemesi normaldir; `promote` ile ilerlet.
- `Degraded`: analiz başarısız; `kubectl argo rollouts -n staging abort demo-app` ve Git'teki değeri geri al.

### Canary trafiği akmıyor

```bash
kubectl -n staging get ingress demo-app -o yaml | grep -A3 canary
kubectl -n ingress-nginx logs deploy/ingress-nginx-controller --tail=50
```

NGINX canary annotation'ları (`nginx.ingress.kubernetes.io/canary*`) yalnızca ingress-nginx ile çalışır; başka controller kullanılıyorsa Rollout `trafficRouting` kaldırılmalı.

### İmaj çekilemiyor (`ErrImagePull`)

```bash
kubectl -n dev describe pod -l app.kubernetes.io/name=demo-app | tail -20
```

GHCR paketi public olmalı. Private ise namespace'e `imagePullSecret` ekle ve values'ta `imagePullSecrets` tanımla.

### Drift geri alınmıyor

`syncPolicy.automated.selfHeal` açık mı kontrol et:

```bash
kubectl -n argocd get application demo-prod -o jsonpath='{.spec.syncPolicy}'
```

Kapalıysa `platform/apps/10-demo-apps.yaml` düzeltilip merge edilmeli.

## Bakım

### Yeni ortam ekleme

1. `environments/<yeni>/values.yaml` oluştur (mevcut birini kopyala).
2. `APP_ENV`, replica, ingress host ve `strategy.type` ayarla.
3. PR + merge. ApplicationSet otomatik `demo-<yeni>` uygulamasını üretir.

### Chart sürümü yükseltme

`platform/apps/*.yaml` içindeki `targetRevision` değiştir, PR aç, Argo CD'nin sync etmesini bekle. Rollouts/ingress gibi CRD içeren chart'larda önce staging'de dene.

### Cluster'ı sıfırlama

```bash
ssh gitops-lab 'sudo /usr/local/bin/k3s-uninstall.sh'
```

Ardından bootstrap adımlarını tekrarla (`docs/bootstrap.md`).

## Yedekleme notu

Tek node k3s, SQLite datastore kullanır. Kritik veri yoktur; tüm durum Git'ten yeniden üretilebilir. Bu, GitOps'un temel avantajıdır: cluster kaybı felaket değil, yeniden kurulumdur.
