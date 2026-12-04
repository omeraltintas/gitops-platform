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

1. `environments/staging/values.yaml` içinde hata oranını `"1"` yap ve PR aç:

   ```yaml
   env:
     APP_ENV: staging
     FAIL_RATE: "1"
   ```

   > Manuel `kubectl set env` self-heal ile geri alınır; kalıcı senaryo için değeri Git üzerinden değiştir.

2. PR `helm` check'inden geçince merge et. Argo CD yeni pod template'ini (env değişikliği) canary olarak yayına alır.

3. İzle:

   ```bash
   kubectl argo rollouts -n staging get rollout demo-app --watch
   kubectl argo rollouts -n staging get analysisrun
   ```

4. Analiz başarısız olunca Rollout `Degraded` olur, canary RS 0'a iner ve stable sürüm trafiği almaya devam eder:

   ```
   RolloutAborted: ... Metric "success-rate" assessed Failed due to failed (3) > failureLimit (2)
   ```

5. Git'te `FAIL_RATE` değerini `"0"` yapıp PR'ı merge et; Rollout eski stabil revizyona döner ve `Healthy` olur.

**Beklenen:** `AnalysisRun` `Failed`, Rollout stable revizyonda kalır, prod etkilenmez.

## 4. Drift detection

**Amaç:** Cluster'daki manuel değişikliğin Git'e geri çekilmesi.

1. Dev replica sayısını elle değiştir (Git'te 1):

   ```bash
   kubectl -n dev scale deploy/demo-app --replicas=4
   ```

2. Anında `OutOfSync` görünür; self-heal birkaç saniye içinde devreye girer:

   ```bash
   kubectl -n dev get deploy demo-app -o jsonpath='{.spec.replicas}'
   kubectl -n argocd get application demo-dev
   ```

**Beklenen:** `OutOfSync` → `Synced`, replica 4 → 1. Prod'da `Rollout` olduğu için aynı senaryo `kubectl argo rollouts -n prod set replicas demo-app 1` ile yapılır.

## Temizlik

```bash
kubectl delete ns dev staging prod
# veya tüm platformu kaldırmak için:
argocd app delete root --cascade
```
