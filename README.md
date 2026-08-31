# ICP multi-node deployment

This chart keeps every ICP replica current when more than one replica is used. It uses the public WSO2 Integration Control Plane **1.2.0** and Micro Integrator **4.5.0** distributions.

MI sends a heartbeat to one address. The chart places a stateless heartbeat broadcaster at that address. For each heartbeat it resolves the ready pod addresses behind the ICP headless Service and sends the original request to every address. Each ICP JVM therefore receives every MI heartbeat and maintains a complete local registry.

```
MI nodes --> broadcaster Service --> every ready ICP pod
browser  --> ICP Service
```

The normal ICP Service uses `ClientIP` affinity so a dashboard session remains on one ICP pod. The broadcaster is independently replicated; any ready broadcaster pod can fan out a heartbeat.

## Prerequisites

- Kubernetes 1.24+ and Helm 3
- Docker or another OCI builder
- A registry reachable by the cluster, or a way to load the three built images into every cluster node
- Existing MI nodes must be able to resolve and reach the broadcaster Service

The image build downloads these public releases:

- `https://github.com/wso2/integration-control-plane/releases/download/v1.2.0/wso2-integration-control-plane-1.2.0.zip`
- `https://github.com/wso2/product-micro-integrator/releases/download/v4.5.0/wso2mi-4.5.0.zip`

## Build and publish images

```bash
cd icp-multi-node
./scripts/build-images.sh

# Tag and push these images to the registry used by the cluster.
# icp-multi-node-icp:1.2.0
# icp-multi-node-mi:4.5.0
# icp-multi-node-broadcaster:0.1.0
```

For an isolated environment, download the two public archives in advance and point the script at them:

```bash
ICP_URL=file:///path/wso2-integration-control-plane-1.2.0.zip \
MI_URL=file:///path/wso2mi-4.5.0.zip \
./scripts/build-images.sh
```

Use `ICP_IMAGE`, `MI_IMAGE`, and `BROADCASTER_IMAGE` to choose the image names when building. Set the corresponding Helm image values to those names after pushing them.

## Install

```bash
helm upgrade --install icp-ha ./icp-multi-node \
  --namespace integration --create-namespace \
  --set icp.image.repository=registry.example.com/icp \
  --set icp.image.tag=1.2.0 \
  --set broadcaster.image.repository=registry.example.com/icp-heartbeat-broadcaster \
  --set broadcaster.image.tag=0.1.0
```

The dashboard endpoint is the `icp-ha-icp-multi-node-icp` Service on port `9743`. Publish that Service through the organization's usual ingress or load-balancer configuration.

The broadcaster endpoint for MI is:

```
https://icp-ha-icp-multi-node-broadcaster.integration.svc.cluster.local:8443/dashboard/api
```

For a different release name or namespace, obtain the exact name with:

```bash
kubectl -n integration get service
```

## Configure existing MI nodes

Set each MI deployment's `deployment.toml` to use the broadcaster, not the ICP dashboard Service:

```toml
[dashboard_config]
dashboard_url = "https://icp-ha-icp-multi-node-broadcaster.integration.svc.cluster.local:8443/dashboard/api"
group_id = "<MI group>"
heartbeat_interval = 5
```

The ICP `mi_super_admin` credentials must match the MI management credentials. Set them during installation rather than relying on the defaults:

```bash
helm upgrade --install icp-ha ./icp-multi-node -n integration \
  --set icp.credentials.username='<MI-admin-user>' \
  --set icp.credentials.password='<MI-admin-password>'
```

Give each MI pod a stable node ID. For a StatefulSet, use the pod name, for example `-Dnode.id=$(POD_NAME)`. Do not point any MI directly at the ICP Service; all heartbeat traffic must use the broadcaster endpoint.

## Included MI example

The chart does not create MI workloads by default because it is intended for existing MI deployments. To create six example MI pods from the public MI image:

```bash
helm upgrade --install icp-ha ./icp-multi-node -n integration --create-namespace \
  --set mi.enabled=true --set mi.replicas=6
```

The example uses a StatefulSet and injects each pod name as its node ID. It is for verifying the deployment; configure customer MI workloads directly as above.

## Operations

- Scale ICP normally: `kubectl -n integration scale deploy/icp-ha-icp-multi-node-icp --replicas=3`. Newly ready pods receive every following heartbeat.
- Scale the broadcaster independently. It holds no state.
- An ICP restart loses only that pod's local view until the next heartbeat arrives.
- The broadcaster returns success when at least one ICP pod accepts a heartbeat. Failed deliveries to other pods are logged and do not prevent delivery to healthy pods.

The broadcaster generates a certificate when `broadcaster.tlsSecretName` is empty. This is suitable only where the MI dashboard client is configured to trust that connection. For a managed certificate, create a TLS Secret containing `tls.crt` and `tls.key`, then install with `--set broadcaster.tlsSecretName=<secret-name>` and ensure MI trusts the issuing CA.
