# Demo senaryoları

Dört senaryo, platformun tamamını uçtan uca gösterir. Her senaryo bağımsız çalıştırılabilir; süreler tek node k3s içindir.

Ön koşul:

```bash
export KUBECONFIG=~/.kube/config-gitops
kubectl get nodes
argocd app list
```

## 1. Image update (dev)

**Amaç:** CI imajı üretir, Git'e yazar, Argo CD uygular.

1. Uygulamada küçük bir değişiklik yapıp `main`'e merge et:

   ```bash
   # apps/demo-app/main.go içinde version string'ini değiştir
   git commit -am "feat: yeni sürüm"
   git push
   ```

2. CI'ı izle:

   ```bash
   gh run watch
   ```

3. CI bittiğinde `environments/dev/values.yaml` içinde yeni `image.tag` (sha-xxxxxxx) olduğunu ve bir PR açıldığını gör. PR `helm` check'i geçince otomatik merge olur.

4. Argo CD ~60 sn içinde yeni tag'i uygular:

   ```bash
   argocd app get demo-dev --refresh
   kubectl -n dev rollout status deploy/demo-app
   curl -s http://dev.192.168.56.20.nip.io/version
   ```

**Beklenen:** `image.tag` commit'te görünür, pod yeni sha ile başlar, `/version` yeni değeri döner.

## 2. PR tabanlı terfi (dev → staging → prod)

**Amaç:** Aynı imajın ortamlar arasında kontrollü ilerlemesi.

1. Terfiyi tetikle (UI veya CLI):

   ```bash
   gh workflow run promote -f from=dev -f to=staging
   ```

2. Açılan PR'ı incele: sadece `environments/staging/values.yaml` değişir.

3. `helm` check'i yeşil olunca merge et. Argo CD staging'i canary ile yayına alır:

   ```bash
   kubectl argo rollouts -n staging get rollout demo-app --watch
   ```

4. Staging sağlıklıysa prod'a terfi et:

   ```bash
   gh workflow run promote -f from=staging -f to=prod
   ```

5. `production` environment'ı manuel onay ister (GitHub → Actions → Run → Review deployments). Onaydan sonra PR merge edilir, prod canary başlar.

**Beklenen:** Her ortam aynı imaj digest'ini kullanır; prod yalnızca onaydan sonra ilerler.

## 3. Otomatik rollback (canary + Prometheus)

**Amaç:** Kötü sürümün otomatik geri alınması.

1. Staging'de hata oranını yükselt:

   ```bash
   kubectl -n staging set env deploy/demo-app FAIL_RATE=0.8
   ```

   > Bu manuel değişiklik self-heal ile geri alınır; kalıcı senaryo için değeri `environments/staging/values.yaml` içinde değiştirip PR aç.

2. Yeni bir imajla canary başlat (values'ta `FAIL_RATE: "0.8"` + yeni tag).

3. İzle:

   ```bash
   kubectl argo rollouts -n staging get rollout demo-app --watch
   kubectl argo rollouts -n staging get analysisrun
   ```

4. Analiz başarısız olunca Rollout `Degraded` olur, canary trafiği stable'a döner ve `abort` kaydı görünür.

**Beklenen:** `AnalysisRun` `Failed`, Rollout stable revizyonda kalır, prod etkilenmez.

## 4. Drift detection

**Amaç:** Cluster'daki manuel değişikliğin Git'e geri çekilmesi.

1. Prod replica sayısını elle değiştir:

   ```bash
   kubectl -n prod scale deploy/demo-app --replicas=1
   ```

   > Prod'da `Rollout` olduğu için `kubectl argo rollouts -n prod set replicas demo-app 1` kullan.

2. Argo CD UI'da `demo-prod` uygulaması `OutOfSync` olur.

3. 60 sn içinde self-heal devreye girer ve replica sayısı Git'teki değere (3) döner:

   ```bash
   kubectl -n prod get rollout demo-app
   argocd app get demo-prod
   ```

**Beklenen:** UI'da `OutOfSync` → `Synced`, replica 3'e döner. Değişiklik log'da Argo CD kullanıcısı olarak görünür.

## Temizlik

```bash
kubectl delete ns dev staging prod
# veya tüm platformu kaldırmak için:
argocd app delete root --cascade
```
