#!/usr/bin/env bash
set -euo pipefail
[[ "$(kubectl config current-context)" == kind-recovery-lab ]]
export WATCH_NAMESPACE=recovery-lab
k() { kubectl -n "$WATCH_NAMESPACE" "$@"; }
kubectl create namespace "$WATCH_NAMESPACE"
./controller &
pid=$!
trap 'kill "$pid"; kubectl delete namespace "$WATCH_NAMESPACE" --wait=false' EXIT
ms() { python3 -c 'import time; print(time.monotonic_ns() // 1000000)'; }
start=$(ms)
k create deployment sample --image=nginx:1.27-alpine
k rollout status deployment/sample --timeout=120s
echo "deploy_ms=$(( $(ms) - start ))"
k annotate deployment sample platformcontrolroom.com/min-replicas=1
for trial in 1 2 3 4 5; do
  start=$(ms)
  k scale deploy/sample --replicas=0

  k wait --for=jsonpath='{.spec.replicas}'=1 deployment/sample --timeout=60s
  k rollout status deployment/sample --timeout=60s
  echo "recovery_ms=$(( $(ms) - start ))"
done
