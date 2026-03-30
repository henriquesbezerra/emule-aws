# Local Run

1. Copie `.env.example` para `.env` e ajuste valores.
2. Execute `make backend-run`.
3. Teste admin API:
   - `GET /admin/api/secrets` com header `X-Admin-Token`.
4. Teste AWS compat:
   - `POST /` com header `X-Amz-Target: secretsmanager.ListSecrets`.
