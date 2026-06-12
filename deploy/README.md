# Sample WordPress Stack for k8s-mini-explorer

Declarative manifests for a WordPress + MySQL workload in Minikube, used to exercise the Go client-go API (pods, deployments, services, endpoints, events).

## Resources

| Kind | Name | Namespace |
|------|------|-----------|
| Namespace | `sample-wordpress` | — |
| Deployment | `wordpress` (2 replicas) | `sample-wordpress` |
| Deployment | `mysql` (1 replica) | `sample-wordpress` |
| Service | `wordpress` (NodePort 30080) | `sample-wordpress` |
| Service | `mysql` (ClusterIP) | `sample-wordpress` |
| Secret | `wordpress-db-credentials` | `sample-wordpress` |
| PVC | `mysql-data` | `sample-wordpress` |

## Deploy

```bash
kubectl apply -k deploy/wordpress
```

Wait for rollouts:

```bash
kubectl rollout status deployment/wordpress -n sample-wordpress
kubectl rollout status deployment/mysql -n sample-wordpress
kubectl get pods,svc,endpoints -n sample-wordpress
```

Open WordPress in the browser:

```bash
minikube service wordpress -n sample-wordpress --url
# or
open "$(minikube service wordpress -n sample-wordpress --url)"
```

## Teardown

```bash
kubectl delete -k deploy/wordpress
```

## Go client-go quick reference

Point your app at the Minikube context (`kubectl config use-context minikube`). The explorer should target namespace **`sample-wordpress`**.

```go
import (
    "context"
    "path/filepath"

    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/clientcmd"
    "k8s.io/client-go/util/homedir"
)

func newClientset() (*kubernetes.Clientset, error) {
    kubeconfig := filepath.Join(homedir.HomeDir(), ".kube", "config")
  // or os.Getenv("KUBECONFIG")
    config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
    if err != nil {
        return nil, err
    }
    return kubernetes.NewForConfig(config)
}

func listPods(ctx context.Context, cs *kubernetes.Clientset) {
    pods, _ := cs.CoreV1().Pods("sample-wordpress").List(ctx, metav1.ListOptions{
        LabelSelector: "app.kubernetes.io/name=wordpress",
    })
    _ = pods
}

func getDeployment(ctx context.Context, cs *kubernetes.Clientset) {
    dep, _ := cs.AppsV1().Deployments("sample-wordpress").Get(ctx, "wordpress", metav1.GetOptions{})
    _ = dep.Status.ReadyReplicas
    _ = dep.Status.Replicas
    _ = dep.Status.UnavailableReplicas
}

func listEvents(ctx context.Context, cs *kubernetes.Clientset) {
    events, _ := cs.CoreV1().Events("sample-wordpress").List(ctx, metav1.ListOptions{})
    _ = events
}

func checkServiceHealth(ctx context.Context, cs *kubernetes.Clientset) {
    svc, _ := cs.CoreV1().Services("sample-wordpress").Get(ctx, "wordpress", metav1.GetOptions{})
    eps, _ := cs.CoreV1().Endpoints("sample-wordpress").Get(ctx, "wordpress", metav1.GetOptions{})
    pods, _ := cs.CoreV1().Pods("sample-wordpress").List(ctx, metav1.ListOptions{
        LabelSelector: "app.kubernetes.io/name=wordpress",
    })
    _, _, _ = svc, eps, pods
}
```

### Useful kubectl checks (mirror what go-client will see)

```bash
kubectl get pods -n sample-wordpress -o wide
kubectl get deployments -n sample-wordpress
kubectl get svc,endpoints -n sample-wordpress
kubectl get events -n sample-wordpress --sort-by='.lastTimestamp'
```

## Notes

- DB credentials in `secret.yaml` are for **local development only**.
- WordPress uses 2 replicas so deployment replica metrics are meaningful.
- MySQL uses a PVC (`mysql-data`); data survives pod restarts but is removed when the namespace is deleted.
