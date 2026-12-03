$ErrorActionPreference = 'Continue'
$env:Path = [System.Environment]::GetEnvironmentVariable('Path', 'Machine') + ';' + [System.Environment]::GetEnvironmentVariable('Path', 'User')

Write-Host '== CLI versions ==' -ForegroundColor Cyan
kubectl version --client 2>&1 | Select-Object -First 1
helm version --short 2>&1
argocd version --client 2>&1 | Select-Object -First 1
kubectl argo rollouts version 2>&1 | Select-Object -First 1

Write-Host "`n== Kubeconfig ==" -ForegroundColor Cyan
Write-Host "KUBECONFIG=$env:KUBECONFIG"
kubectl config current-context 2>&1

Write-Host "`n== Cluster ==" -ForegroundColor Cyan
kubectl get nodes -o wide 2>&1
kubectl get storageclass 2>&1

Write-Host "`n== Argo CD ==" -ForegroundColor Cyan
kubectl -n argocd get pods 2>&1
argocd app list 2>&1
