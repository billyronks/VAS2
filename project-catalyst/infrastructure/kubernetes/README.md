# Kubernetes Deployment Guide

This directory provides Helm assets to deploy the Catalyst platform into Kubernetes clusters across staging and production environments.

## Prerequisites
- Kubernetes v1.27+
- Helm 3.12+
- cert-manager for TLS certificates
- External Kafka and PostgreSQL endpoints (or operators such as Strimzi/Citus)
- SPIRE or other mTLS identity provider if using mutual TLS

## Deployment

```bash
helm repo add catalyst ./helm-charts/catalyst-platform
helm install catalyst catalyst/catalyst-platform \
  --set global.imageRegistry=registry.example.com/catalyst \
  --set sdpCore.image=sdp-core:v1.0.0 \
  --set umhCore.image=umh-core:v1.0.0
```

Override values for geo-distributed regions:

```bash
helm upgrade catalyst catalyst/catalyst-platform \
  --set global.kafkaBrokers="kafka-a:9092,kafka-b:9092" \
  --set sdpCore.replicas=4 \
  --set umhCore.replicas=6
```

## Observability
- Each service exposes `/metrics` on the metrics port for Prometheus scraping.
- OpenTelemetry exporters can be configured via additional environment variables in `values.yaml`.

## Security Hardening
- Use Kubernetes secrets to mount TLS key pairs referenced via `*_TLS_CERT` and `*_TLS_KEY` variables.
- Configure NetworkPolicies restricting traffic between microservices and Kafka/PostgreSQL endpoints.
- Enable PodSecurityStandards baseline or restricted profiles depending on tenant requirements.

## Day-2 Operations
- Autoscale using `HorizontalPodAutoscaler` targeting CPU usage or custom metrics (TPS, CPS).
- Schedule chaos experiments (e.g., via Litmus) to validate failover assumptions.
- Mirror production traffic into the sandbox namespace for regression testing before feature rollout.
