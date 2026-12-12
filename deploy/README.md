# Olimo production

The workflow deploys the backend on push to main. Manual runs only check SSH.
The frontend is a separate static Vite build in /var/www/olimo.
The host configuration is installed separately from the image rollout.

- /opt/olimotracker contains compose.yaml, a root-only .env and current-tag.
  The .env uses PG_HOST=pg, PG_PORT=5432, HTTP_HOST=0.0.0.0, HTTP_PORT=8080,
  and the other fields from .env.example plus APP_TAG (the deployed Git SHA).
  Never commit this file.
- The deploy account has no Docker group access. Its root-owned authorized_keys
  forces /usr/local/sbin/olimo-ssh with restrict. The sudo rule permits only
  /usr/local/sbin/olimo-deploy without arguments. Both scripts are root-owned.
  The repository secrets are OLIMO_HOST, OLIMO_KNOWN_HOSTS and OLIMO_DEPLOY_KEY.
- Only the app image is changed by a release. The previous image is retried
  on failure. Database migrations are not reversed. Back up PostgreSQL before
  schema changes. Never use docker compose down -v on production.
- Run docker compose ps from /opt/olimotracker. GET /user/me without a token
  should return 401. The database is on the internal network only.
- The nginx site starts with olimo-http while DNS is pending. olimo-tls.timer
  checks DNS every 30 minutes. The script expects a single direct A record
  pointing to the server and no separate IPv6 address. It uses Certbot webroot
  and switches to olimo-https on successful issuance. The renewal deploy hook
  reloads nginx. Check journalctl -u olimo-tls.service for errors.
