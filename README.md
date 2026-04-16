# sotc-cloud-manager

OTC Cloud Controller Manager for RKE2 on Swiss Open Telekom Cloud.

Bridges Kubernetes `LoadBalancer` Services to OTC Elastic Load Balancer (ELB v3) with automatic EIP allocation.

## Related Repositories

| Repository | Purpose |
|-----------|---------|
| [sotc-infra](https://github.com/Wolfslight-Forgehouse/sotc-infra) | Terraform infrastructure provisioning |
| [sotc-platform](https://github.com/Wolfslight-Forgehouse/sotc-platform) | Kubernetes platform (Rancher templates, ArgoCD, policies) |

## Architecture

See [ADR-001](https://github.com/Wolfslight-Forgehouse/sotc-platform/blob/main/docs/ADR/001-repo-architecture.md) for the repository split rationale.

## Development

```bash
make build
make test
make docker-build
```

## Helm Chart

```bash
helm install otc-ccm helm/otc-cloud-manager/ \
  --namespace kube-system \
  --set otc.authUrl=https://iam-pub.eu-ch2.sc.otc.t-systems.com/v3 \
  --set otc.projectId=<YOUR_PROJECT_ID> \
  --set otc.domainName=<YOUR_DOMAIN>
```
