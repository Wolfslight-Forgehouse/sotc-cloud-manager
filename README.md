# sotc-cloud-manager

OTC Cloud Controller Manager for RKE2 on Swiss Open Telekom Cloud.

Bridges Kubernetes `LoadBalancer` Services to OTC Elastic Load Balancer (ELB v3) with automatic EIP allocation.

## Related Repositories

| Repository | Purpose |
|-----------|---------|
| [sotc-infra](https://github.com/Wolfslight-Forgehouse/sotc-infra) | Terraform infrastructure provisioning |
| [sotc-platform](https://github.com/Wolfslight-Forgehouse/sotc-platform) | Kubernetes platform (Rancher templates, ArgoCD, policies) |

## Architecture

See [ADR-001](https://github.com/Wolfslight-Forgehouse/sotc-platform/blob/main/docs/ADR-001-REPO-ARCHITECTURE.md) for the repository split rationale.

---

## How-To: Build and Deploy the CCM

### Prerequisites

- Go 1.27+
- Docker (for container builds)
- Helm 3.14+
- A running RKE2 cluster on Swiss OTC with `cloud-provider-name: external`
- OTC AK/SK credentials (see [Credentials Setup](#credentials-setup))

### 1. Build Locally

```bash
git clone https://github.com/Wolfslight-Forgehouse/sotc-cloud-manager.git
cd sotc-cloud-manager

# Build binary
make build

# Run tests
make test

# Build Docker image
make docker-build
```

### 2. Deploy via Helm (Manual)

```bash
# Create the cloud-config secret
kubectl create secret generic swiss-otc-cloud-config \
  --namespace kube-system \
  --from-literal=cloud.conf="$(cat <<EOF
auth:
  auth_url: https://iam-pub.eu-ch2.sc.otc.t-systems.com/v3
  access_key: YOUR_ACCESS_KEY
  secret_key: YOUR_SECRET_KEY
  project_id: YOUR_PROJECT_ID
region: eu-ch2
network:
  vpc_id: YOUR_VPC_ID
  subnet_id: YOUR_NEUTRON_NETWORK_ID   # Terraform: vpc_subnet_v1.subnet_id
  network_id: YOUR_VPC_SUBNET_ID       # Terraform: vpc_subnet_v1.id
loadbalancer:
  availability_zones: [eu-ch2a]
metadata:
  cluster_id: YOUR_CLUSTER_NAME
EOF
)"

# Pull secret for the private GHCR image (token with read:packages)
kubectl create secret docker-registry ghcr-pull-secret \
  --namespace kube-system --docker-server=ghcr.io \
  --docker-username=YOUR_GITHUB_USER --docker-password=YOUR_TOKEN

# Only when upgrading a release that created swiss-otc-cloud-config itself
# (e.g. installed by sotc-infra): keep Helm from deleting the Secret
kubectl annotate secret swiss-otc-cloud-config -n kube-system \
  helm.sh/resource-policy=keep --overwrite

# Install CCM
helm upgrade --install swiss-otc-ccm helm/otc-cloud-manager/ \
  --namespace kube-system \
  --set existingSecret=swiss-otc-cloud-config \
  --set 'imagePullSecrets[0].name=ghcr-pull-secret' \
  --wait --timeout 120s

# Verify
kubectl get pods -n kube-system -l app.kubernetes.io/name=swiss-otc-ccm
```

### 3. Deploy via GitHub Actions (CI/CD)

The `ccm-deploy.yml` workflow runs on self-hosted OTC runners:

1. Go to **Actions → CCM Deploy (Helm)**
2. Set `dry_run: false`
3. Click **Run workflow**

Requires a self-hosted runner with kubeconfig access to the cluster.

### 4. Verify LoadBalancer Integration

```bash
# Create a test LoadBalancer service
kubectl create deployment test-app --image=nginx
kubectl expose deployment test-app --type=LoadBalancer --port=80

# Wait for ELB provisioning (~2 min)
kubectl get svc test-app -w
# NAME       TYPE           EXTERNAL-IP      PORT(S)
# test-app   LoadBalancer   80.xxx.xxx.xxx   80:31234/TCP

# Cleanup
kubectl delete svc test-app
kubectl delete deployment test-app
```

---

## Credentials Setup

### OTC Access Key / Secret Key

1. Log in to [OTC Console](https://console.otc.t-systems.com) (eu-ch2)
2. Click your username (top-right) → **My Credentials**
3. Go to **Access Keys** → **Create Access Key**
4. Download immediately — the Secret Key is shown only once

### GitHub Actions Secrets

Navigate to **Settings → Secrets and variables → Actions** in this repo:

| Secret | Value | Where to Find |
|--------|-------|---------------|
| `OTC_ACCESS_KEY` | AK... | OTC Console → My Credentials |
| `OTC_SECRET_KEY` | SK... | Shown once at creation |
| `OTC_PROJECT_ID` | Project UUID | OTC Console → My Credentials → Projects |
| `GHCR_PULL_TOKEN` | GitHub PAT with `read:packages` | GitHub → Settings → Developer Settings |

### OTC IAM Endpoint

For Swiss OTC (eu-ch2):
```
https://iam-pub.eu-ch2.sc.otc.t-systems.com/v3
```

> **Important:** Swiss OTC uses `iam-pub` (not `iam`) and the `.sc.` infix in the domain.

---

## Configuration Reference

### Helm Values

| Parameter | Default | Description |
|-----------|---------|-------------|
| `existingSecret` | `""` | Secret with key `cloud.conf`; replaces all `cloudConfig.*` values |
| `image.tag` | `v0.1.0` | Image tag to deploy |
| `imagePullSecrets` | `[]` | Pull secrets for the private GHCR package |
| `cloudConfig.auth.accessKey`, `secretKey` | `""` | OTC AK/SK |
| `cloudConfig.auth.username`, `password` | `""` | IAM password auth, used when no access key is set |
| `cloudConfig.auth.userDomainName` | `""` | OTC domain name (password auth) |
| `cloudConfig.auth.projectId` | `""` | OTC project UUID, **required** |
| `cloudConfig.auth.projectName` | `""` | Only used in log output |
| `cloudConfig.region` | `eu-ch2` | OTC region |
| `cloudConfig.network.vpcId` | `""` | VPC ID |
| `cloudConfig.network.subnetId` | `""` | Neutron Network ID (Terraform `vpc_subnet_v1.subnet_id`) |
| `cloudConfig.network.networkId` | `""` | VPC Subnet UUID (Terraform `vpc_subnet_v1.id`) |
| `cloudConfig.metadata.clusterId` | `""` | Cluster identifier |

### Supported Services

| OTC Service | Kubernetes Resource | Action |
|-------------|-------------------|--------|
| ELB v3 | `Service (LoadBalancer)` | Auto-create ELB + EIP |
| ECS | `Node` | Node lifecycle management |
