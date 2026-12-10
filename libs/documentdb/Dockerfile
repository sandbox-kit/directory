# Local dev stand-in for Amazon DocumentDB 8.0 (MongoDB 8 wire protocol).
FROM mongo:8.0

# Init runs on first container start (empty data dir), not at image build time.
RUN cat > /docker-entrypoint-initdb.d/01-app-user.sh <<'SCRIPT'
#!/bin/bash
set -euo pipefail

: "${MONGO_INITDB_ROOT_USERNAME:?}"
: "${MONGO_INITDB_ROOT_PASSWORD:?}"
: "${MONGO_APP_USERNAME:?}"
: "${MONGO_APP_PASSWORD:?}"
: "${MONGO_APP_DATABASE:?}"

mongosh -u "${MONGO_INITDB_ROOT_USERNAME}" -p "${MONGO_INITDB_ROOT_PASSWORD}" --authenticationDatabase admin <<EOF
db.getSiblingDB('${MONGO_APP_DATABASE}').createUser({
  user: '${MONGO_APP_USERNAME}',
  pwd: '${MONGO_APP_PASSWORD}',
  roles: [{ role: 'readWrite', db: '${MONGO_APP_DATABASE}' }]
});
EOF
SCRIPT
RUN chmod +x /docker-entrypoint-initdb.d/01-app-user.sh

EXPOSE 27017