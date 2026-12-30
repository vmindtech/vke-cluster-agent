# vke-cluster-agent
vMind Kubernetes Engine Cluster Agent for cluster action

## TLS

The agent verifies the server certificates of Keystone (`VKE_IDENTITY_URL`) and the VKE API (`VKE_URL`) against the system CA pool.

If one of these addresses uses a certificate from a private CA, set `VKE_CA_CERT` to the PEM encoded CA certificate(s). They are trusted in addition to the system CAs. With the Helm chart, add it under `environments`:

```yaml
environments:
  VKE_CA_CERT: |
    -----BEGIN CERTIFICATE-----
    ...
    -----END CERTIFICATE-----
```
