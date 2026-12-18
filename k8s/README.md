# Kubernetes (Kustomize + Tilt)

## Layout

- `base/` – production-oriented Deployments and Services for the five app services.
- `overlays/dev/` – app services plus dev infrastructure Deployments (single replica, ephemeral `emptyDir` storage), Mongo replica-set init Job, and dev configs.
- `overlays/prod/` – app services only (2 replicas + PodDisruptionBudget); production infra is intentionally external and handled separately.

All images are published to the local registry running at `localhost:5000`:
- dev tag: `localhost:5000/<service>:dev`
- prod tag: `localhost:5000/<service>:prod`

## Run dev with Tilt

```bash
tilt up
```

Tilt builds each service with its Dockerfile, pushes to `localhost:5000`, and applies `k8s/overlays/dev`.
It also forwards:
- auth-service `3002`
- order-service `3003`
- delivery-service `8084`
- Grafana `4300`
- Kafka UI `8090`

Stop any local Docker Compose infra first if those ports conflict.

## Apply dev without Tilt

Build and push images manually, then apply the overlay:

```bash
for svc in auth-service order-service inventory-service payment-service delivery-service; do
  docker build -t localhost:5000/$svc:dev -f $svc/Dockerfile .
  docker push localhost:5000/$svc:dev
done

kubectl apply -k k8s/overlays/dev
```

## Production

Production overlay contains only the app services:

```bash
for svc in auth-service order-service inventory-service payment-service delivery-service; do
  docker build -t localhost:5000/$svc:prod -f $svc/Dockerfile .
  docker push localhost:5000/$svc:prod
done

kubectl apply -k k8s/overlays/prod
```

Before applying prod, update `k8s/overlays/prod/configs/` with real external endpoints/credentials.
The auth-service config is generated as a Secret; prefer replacing it with your secret manager/ExternalSecret setup.
Production OTel endpoint is intentionally empty until you provide the observability backend.
