# SecretsManager Compatibility Matrix

| Action | Status | Notes |
|---|---|---|
| CreateSecret | Supported | Via `POST /` + `X-Amz-Target` |
| GetSecretValue | Supported | Retorna `SecretString` e `VersionId` |
| PutSecretValue | Supported | Usa controle por `version_id` |
| UpdateSecret | Supported | Mesmo fluxo de update |
| DeleteSecret | Supported | Remove secret e versões |
| DescribeSecret | Supported | Metadados básicos |
| ListSecrets | Supported | Lista nome e atualização |
| Others | Unsupported | Retorna `UnsupportedOperationException` |
