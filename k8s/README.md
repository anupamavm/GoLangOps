# Deploy GoLangOps to Rancher Desktop Kubernetes

## Prerequisites

1. Install Rancher Desktop from https://rancherdesktop.io/
2. Enable Kubernetes in Rancher Desktop settings
3. Set `dockerd (moby)` as container runtime in Rancher Desktop

## Deployment Steps

### 1. Build the Docker image

```powershell
# Make sure Rancher Desktop is running
docker build -t golangops-api:latest -f Dockerfile .
```

### 2. Deploy to Kubernetes

```powershell
# Apply all manifests
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/postgres-pvc.yaml
kubectl apply -f k8s/postgres-secret.yaml
kubectl apply -f k8s/postgres-deployment.yaml
kubectl apply -f k8s/api-configmap.yaml
kubectl apply -f k8s/api-deployment.yaml
```

### 3. Verify deployment

```powershell
# Check all resources
kubectl get all -n golangops

# Check logs
kubectl logs -f deployment/golangops-api -n golangops
kubectl logs -f deployment/postgres -n golangops
```

### 4. Access the application

- API: http://localhost:30080
- Health check: http://localhost:30080/health

## Useful Commands

```powershell
# Watch pod status
kubectl get pods -n golangops -w

# Access API pod shell
kubectl exec -it deployment/golangops-api -n golangops -- /bin/sh

# Access Postgres pod
kubectl exec -it deployment/postgres -n golangops -- psql -U postgres -d golangops

# View API logs
kubectl logs -f deployment/golangops-api -n golangops

# Restart API deployment
kubectl rollout restart deployment/golangops-api -n golangops

# Delete everything
kubectl delete namespace golangops
```

## Troubleshooting

### Image not found

If you get "ImagePullBackOff" error, ensure:

1. The image is built: `docker images | grep golangops-api`
2. `imagePullPolicy: Never` is set in the deployment

### Database connection issues

Check if postgres is ready:

```powershell
kubectl get pods -n golangops
kubectl logs deployment/postgres -n golangops
```

### Port already in use

If port 30080 is in use, edit `api-deployment.yaml` and change the `nodePort` value.
