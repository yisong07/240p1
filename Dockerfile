FROM golang:1.22-alpine

RUN apk add --no-cache \
    wget \
    curl \
    git \
    ca-certificates \
    tzdata \
    postgresql15 \
    postgresql15-client \
    nginx \
    supervisor \
    bash \
    nodejs \
    npm

WORKDIR /app

COPY backend/go.mod backend/go.sum* ./
RUN go mod tidy

COPY backend/ ./backend/
COPY database/init/ ./database/init/

WORKDIR /app/backend
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

WORKDIR /app

COPY frontend/package.json ./
RUN npm install --registry=https://registry.npmmirror.com

COPY frontend/ ./
COPY frontend/nginx.conf /etc/nginx/http.d/default.conf
RUN npm run build

RUN mkdir -p /var/log/supervisor /etc/supervisor/conf.d /run/nginx

RUN echo '[supervisord]' > /etc/supervisord.conf && \
    echo 'nodaemon=true' >> /etc/supervisord.conf && \
    echo 'user=root' >> /etc/supervisord.conf && \
    echo 'logfile=/var/log/supervisor/supervisord.log' >> /etc/supervisord.conf && \
    echo 'pidfile=/var/run/supervisord.pid' >> /etc/supervisord.conf && \
    echo '' >> /etc/supervisord.conf && \
    echo '[program:postgres]' >> /etc/supervisord.conf && \
    echo 'command=su - postgres -c "/usr/bin/postgres -D /var/lib/postgresql/15/data"' >> /etc/supervisord.conf && \
    echo 'stdout_logfile=/var/log/supervisor/postgres.log' >> /etc/supervisord.conf && \
    echo 'stderr_logfile=/var/log/supervisor/postgres_err.log' >> /etc/supervisord.conf && \
    echo 'autorestart=true' >> /etc/supervisord.conf && \
    echo 'priority=5' >> /etc/supervisord.conf && \
    echo 'stopsignal=KILL' >> /etc/supervisord.conf && \
    echo '' >> /etc/supervisord.conf && \
    echo '[program:backend]' >> /etc/supervisord.conf && \
    echo 'command=sh -c "sleep 15 && /app/backend/main"' >> /etc/supervisord.conf && \
    echo 'environment=SERVER_PORT="8080",SERVER_MODE="dev",DB_HOST="localhost",DB_PORT="5432",DB_USER="postgres",DB_PASSWORD="password",DB_NAME="hc_db",DB_SSLMODE="disable",JWT_SECRET="headcount-cockpit-jwt-secret-key-2025",JWT_EXPIRE_HOURS="24"' >> /etc/supervisord.conf && \
    echo 'stdout_logfile=/var/log/supervisor/backend.log' >> /etc/supervisord.conf && \
    echo 'stderr_logfile=/var/log/supervisor/backend_err.log' >> /etc/supervisord.conf && \
    echo 'autorestart=true' >> /etc/supervisord.conf && \
    echo 'priority=10' >> /etc/supervisord.conf && \
    echo '' >> /etc/supervisord.conf && \
    echo '[program:nginx]' >> /etc/supervisord.conf && \
    echo 'command=/usr/sbin/nginx -g "daemon off;"' >> /etc/supervisord.conf && \
    echo 'stdout_logfile=/var/log/supervisor/nginx.log' >> /etc/supervisord.conf && \
    echo 'stderr_logfile=/var/log/supervisor/nginx_err.log' >> /etc/supervisord.conf && \
    echo 'autorestart=true' >> /etc/supervisord.conf && \
    echo 'priority=20' >> /etc/supervisord.conf

RUN echo '#!/bin/bash' > /entrypoint.sh && \
    echo 'set -e' >> /entrypoint.sh && \
    echo '' >> /entrypoint.sh && \
    echo 'mkdir -p /var/lib/postgresql/15/data /run/postgresql' >> /entrypoint.sh && \
    echo 'chown -R postgres:postgres /var/lib/postgresql /run/postgresql' >> /entrypoint.sh && \
    echo '' >> /entrypoint.sh && \
    echo 'if [ ! -d "/var/lib/postgresql/15/data/base" ]; then' >> /entrypoint.sh && \
    echo '    su - postgres -c "initdb -D /var/lib/postgresql/15/data"' >> /entrypoint.sh && \
    echo 'fi' >> /entrypoint.sh && \
    echo '' >> /entrypoint.sh && \
    echo 'supervisord -c /etc/supervisord.conf' >> /entrypoint.sh && \
    echo '' >> /entrypoint.sh && \
    echo 'echo "Waiting for PostgreSQL to be ready..."' >> /entrypoint.sh && \
    echo 'for i in $(seq 1 30); do' >> /entrypoint.sh && \
    echo '    if pg_isready -U postgres > /dev/null 2>&1; then' >> /entrypoint.sh && \
    echo '        echo "PostgreSQL is ready!"' >> /entrypoint.sh && \
    echo '        su - postgres -c "psql -c \\"ALTER USER postgres PASSWORD '\''password'\''\\"" 2>/dev/null || true' >> /entrypoint.sh && \
    echo '        su - postgres -c "createdb hc_db" 2>/dev/null || true' >> /entrypoint.sh && \
    echo '        break' >> /entrypoint.sh && \
    echo '    fi' >> /entrypoint.sh && \
    echo '    echo "Waiting... ($i/30)"' >> /entrypoint.sh && \
    echo '    sleep 1' >> /entrypoint.sh && \
    echo 'done' >> /entrypoint.sh && \
    echo '' >> /entrypoint.sh && \
    echo 'tail -f /dev/null' >> /entrypoint.sh

RUN chmod +x /entrypoint.sh
RUN touch /var/log/supervisor/supervisord.log

EXPOSE 8080 80

ENTRYPOINT ["/entrypoint.sh"]
