# Bootstrap (sıfırdan kurulum)

Bu doküman, boş bir Ubuntu 24.04 VM'inden çalışan platforma giden adımları kaydeder.

## 1. VM

| Ayar | Değer |
|---|---|
| RAM / vCPU / Disk | 8 GB / 4 / 50 GB |
| Ağ | NAT (internet) + Host-only `192.168.56.20/24` |
| Kullanıcı | `omer` (sudo) |
| Hostname | `gitops-lab-01.lab` |

Host-only adaptör Windows tarafında `192.168.56.1/24` olmalıdır. `192.168.56.10` mevcut lab VM'i için ayrılmıştır, kullanılmaz.

Statik IP (`/etc/netplan/99-static.yaml`):

```yaml
network:
  version: 2
  renderer: networkd
  ethernets:
    enp0s3:
      dhcp4: true
    enp0s8:
      dhcp4: false
      addresses: [192.168.56.20/24]
      nameservers:
        addresses: [8.8.8.8, 1.1.1.1]
```

Cloud-init'in ağ dosyasını ezmemesi için `/etc/cloud/cloud.cfg.d/99-disable-network-config.cfg`:

```yaml
network: {config: disabled}
```

## 2. k3s

```bash
curl -sfL https://get.k3s.io | INSTALL_K3S_EXEC="server \
  --disable traefik \
  --write-kubeconfig-mode 644 \
  --tls-san 192.168.56.20 \
  --tls-san gitops-lab-01.lab \
  --node-ip 192.168.56.20 \
  --node-name gitops-lab-01" sh -
```

Neden bu bayraklar?

- `--disable traefik`: ingress-nginx kullanıyoruz; iki controller çakışmasın.
- `--tls-san`: API server sertifikasına host-only IP ve hostname eklensin.
- `--node-ip`: ServiceLB'nin `LoadBalancer` IP'si olarak NAT adresi (`10.0.2.15`) değil, erişilebilir adres kullanılsın.

> Not: `--node-ip` sonradan değiştirilirse k3s node kaydını kaybedip crash loop'a girebilir. Bu durumda `/var/lib/rancher/k3s/server/db` temizlenip yeniden başlatılır.

Kubeconfig'i host'a al:

```powershell
scp omer@192.168.56.20:/etc/rancher/k3s/k3s.yaml $HOME\.kube\config-gitops
(Get-Content $HOME\.kube\config-gitops) -replace '127.0.0.1', '192.168.56.20' |
  Set-Content $HOME\.kube\config-gitops
$env:KUBECONFIG = "$HOME\.kube\config-gitops"
kubectl get nodes
```

## 3. Argo CD

```bash
helm repo add argo https://argoproj.github.io/argo-helm
helm repo update
helm upgrade --install argocd argo/argo-cd \
  --namespace argocd --create-namespace \
  --version 10.20.4 \
  -f platform/argocd/values.yaml
```

## 4. Root application

```bash
kubectl apply -f platform/bootstrap/root-app.yaml
```

`root`, `platform/apps` klasörünü izler ve sırayla şunları kurar:

1. `argo-rollouts` (wave -10)
2. `ingress-nginx`, `monitoring` (wave 0)
3. `demo-apps` ApplicationSet (wave 10)

İzleme:

```bash
kubectl -n argocd get applications
argocd app list
```

## 5. Doğrulama

```bash
kubectl get nodes
kubectl -n argocd get pods
kubectl -n dev,staging,prod get pods
curl -s http://dev.192.168.56.20.nip.io/version
```

## 6. GitHub tarafı

- `GH_PAT` secret'ı (repo + workflow + pull_request yetkileri) eklenir; `GITHUB_TOKEN` ile açılan PR'lar yeni workflow tetiklemez.
- Branch protection: `main` için PR zorunlu, `helm` status check zorunlu.
- `production` environment: required reviewer.
- Labels: `image-update`, `promotion`, `rollback`.
- Auto-merge açık.
