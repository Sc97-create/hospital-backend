# Floato Healthcare – Staging Deployment Documentation

**Environment:** Staging  
**Hosting:** DigitalOcean – Ubuntu  
**Backend:** Golang  
**Frontend:** React + Vite  
**Web Server / Reverse Proxy:** Nginx  
**Backend Port:** 8080

---

## 1. Deployment Architecture

The staging environment uses the following architecture:

```text
                    Browser
                       |
                       |
             https://stg.floatohealth.com
                       |
                       v
                     NGINX
                       |
                 React Frontend
                  Static Files
                       |
                       |
             API Requests (HTTPS)
                       |
                       v
            api.floatohealth.com
                       |
                       v
                     NGINX
                       |
                Reverse Proxy
                       |
                       v
               Go Backend :8080
                       |
                       v
                   Database
```

### Domain configuration

| Component | Domain |
|---|---|
| Frontend | https://stg.floatohealth.com |
| Backend API | https://api.floatohealth.com |
| Local frontend | http://localhost:5173 |
| Local backend | http://localhost:9069 |
| Staging backend port | 8080 |

---

## 2. Server Directory Structure

We created a separate location for application code and server configuration.

```text
/
├── etc/
│   └── floato/
│       ├── staging.env
│       └── keys/
│           ├── jwt-private.pem
│           └── jwt-public.pem
│
├── opt/
│   └── floato/
│       └── app/
│           ├── cmd/
│           │   └── main.go
│           ├── go.mod
│           ├── go.sum
│           └── floato-server
│
└── var/
    └── www/
        └── floato/
            └── app/
                ├── src/
                ├── package.json
                ├── .env.staging
                └── dist/
```

**Directory responsibilities:**

| Directory | Purpose |
|---|---|
| `/opt/floato/app` | Backend application |
| `/etc/floato` | Backend environment configuration |
| `/etc/floato/keys` | JWT RSA key pair |
| `/var/www/floato/app` | Frontend application |
| `/var/www/floato/app/dist` | Compiled frontend files |

---

## 3. Backend Environment Configuration

Created the staging environment file:

```bash
sudo mkdir -p /etc/floato
sudo nano /etc/floato/staging.env
```

Important configuration values:

```env
APP_ENV=staging
PORT=8080

DB_HOST=your-db-host
DB_PORT=5432
DB_USER=your-db-user
DB_PASSWORD=your-db-password
DB_NAME=your-db-name

JWT_PRIVATE_KEY_PATH=/etc/floato/keys/jwt-private.pem
JWT_PUBLIC_KEY_PATH=/etc/floato/keys/jwt-public.pem
JWT_SIGNING_ALGORITHM=RS256

FRONTEND_URL=https://stg.floatohealth.com
```

Actual database and SMTP credentials are stored only on the server and must not be committed to GitHub.

### File permissions

```bash
sudo chown root:root /etc/floato/staging.env
sudo chmod 600 /etc/floato/staging.env
```

The Go application receives these variables through systemd.

---

## 4. JWT RSA Key Generation

Generated an RSA 3072-bit private key.

### Create directory

```bash
sudo mkdir -p /etc/floato/keys
sudo chmod 700 /etc/floato/keys
```

### Generate private key

```bash
sudo openssl genpkey \
-algorithm RSA \
-pkeyopt rsa_keygen_bits:3072 \
-out /etc/floato/keys/jwt-private.pem
```

### Generate public key

```bash
sudo openssl pkey \
-in /etc/floato/keys/jwt-private.pem \
-pubout \
-out /etc/floato/keys/jwt-public.pem
```

### Permissions

```bash
sudo chmod 600 /etc/floato/keys/jwt-private.pem
sudo chmod 644 /etc/floato/keys/jwt-public.pem
```

### Verify keys

```bash
sudo openssl pkey \
-in /etc/floato/keys/jwt-private.pem \
-check -noout
```

```bash
sudo openssl pkey \
-pubin \
-in /etc/floato/keys/jwt-public.pem \
-noout
```

**JWT implementation:**

- RS256 is used for token signing.
- Private key signs access tokens.
- Public key verifies access tokens.
- Private key must never be exposed to the frontend or committed to GitHub.

---

## 5. Backend Configuration Loading

Local development loads:

```text
deploy/local/.env
```

Staging loads environment variables through systemd.

The application uses:

```go
viper.AutomaticEnv()
```

For staging, we do not need `godotenv.Load()` because systemd injects environment variables into the Go process.

The application should use environment-specific configuration without relying on the working directory to locate server secrets.

---

## 6. Backend Deployment

### Git branch

The staging code is deployed from:

```text
main
```

### Clone repository

```bash
cd /opt/floato

git clone -b main YOUR_GITHUB_REPOSITORY_URL app

cd app
```

### Download dependencies

```bash
go mod download
```

### Check server architecture

```bash
uname -m
```

The server architecture is:

```text
x86_64
```

### Build Go binary

The Go entry point is:

```text
cmd/main.go
```

Build command:

```bash
GOOS=linux GOARCH=amd64 go build \
-o floato-server ./cmd
```

The generated binary:

```text
/opt/floato/app/floato-server
```

---

## 7. Systemd Service Configuration

Created:

```text
/etc/systemd/system/floato.service
```

Configuration:

```ini
[Unit]
Description=Floato Staging Backend
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/floato/app
EnvironmentFile=/etc/floato/staging.env
ExecStart=/opt/floato/app/floato-server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### Enable and start service

```bash
sudo systemctl daemon-reload
sudo systemctl enable floato
sudo systemctl start floato
```

### Check service status

```bash
sudo systemctl status floato
```

Quick check:

```bash
sudo systemctl is-active floato
```

Expected:

```text
active
```

### Application logs

```bash
sudo journalctl -u floato -f
```

---

## 8. Frontend Environment Configuration

Frontend uses React + Vite.

Created:

```text
/var/www/floato/app/.env.staging
```

Configuration:

```env
VITE_API_BASE_URL=https://api.floatohealth.com
VITE_APP_URL=https://stg.floatohealth.com
```

Local development configuration:

```env
VITE_API_BASE_URL=http://localhost:9069
VITE_APP_URL=http://localhost:5173
```

### API client configuration

Updated `api-client.ts` to remove the hardcoded localhost URL.

```typescript
const apiClient = axios.create({
    baseURL: `${import.meta.env.VITE_API_BASE_URL}/api/v1`,
});
```

This allows the frontend to use the appropriate API URL based on the Vite build mode.

### Build staging frontend

```bash
cd /var/www/floato/app

npm install

npm run build -- --mode staging
```

Vite reads `.env.staging` and generates the production-ready static files inside:

```text
dist/
```

---

## 9. Nginx Frontend Configuration

Nginx serves the compiled React frontend.

Frontend document root:

```text
/var/www/floato/app/dist
```

Configuration:

```nginx
server {
    listen 80;
    server_name stg.floatohealth.com;

    root /var/www/floato/app/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }
}
```

The `try_files` configuration supports React Router navigation.

---

## 10. Nginx Backend Reverse Proxy

Backend runs internally on:

```text
127.0.0.1:8080
```

Public API domain:

```text
api.floatohealth.com
```

### Issue encountered

Initially, the API returned 404 even though the Go backend was running.

We investigated and found that Certbot had inserted two Nginx server blocks inside:

```text
/etc/nginx/sites-available/default
```

Both contained:

```nginx
return 404; # managed by Certbot
```

These blocks were catching requests instead of forwarding them to Go.

### Resolution

Updated the API server blocks to use the reverse proxy.

Final API configuration:

```nginx
server {
    listen 80;
    listen [::]:80;

    server_name api.floatohealth.com;

    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;

    server_name api.floatohealth.com;

    ssl_certificate /etc/letsencrypt/live/api.floatohealth.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.floatohealth.com/privkey.pem;

    include /etc/letsencrypt/options-ssl-nginx.conf;
    ssl_dhparam /etc/letsencrypt/ssl-dhparams.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;

        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

The important directive is:

```nginx
proxy_pass http://127.0.0.1:8080;
```

It forwards incoming API requests to the Go backend while preserving the request path.

### Validate and reload

```bash
sudo nginx -t
```

If successful:

```bash
sudo systemctl reload nginx
```

---

## 11. SSL Certificate Configuration

Certbot is used for HTTPS certificates.

Certificates observed during deployment:

- `floatohealth.com`
- `stg.floatohealth.com`
- `api.floatohealth.com`

API certificate paths:

```text
/etc/letsencrypt/live/api.floatohealth.com/fullchain.pem
/etc/letsencrypt/live/api.floatohealth.com/privkey.pem
```

### Certificate verification

```bash
sudo certbot certificates
```

### Renewal test

```bash
sudo certbot renew --dry-run
```

---

## 12. Troubleshooting Performed

### Issue 1: API hostname not found

The frontend initially used:

```text
stg-api.floatohealth.com
```

The actual backend domain was:

```text
api.floatohealth.com
```

Updated `.env.staging` accordingly.

### Issue 2: Invalid certificate

Identified that certificates needed to cover the actual domains being accessed.

Configured the API domain certificate.

### Issue 3: API returned 404

Direct backend test:

```bash
curl -i http://127.0.0.1:8080/api/v1/authentication/login
```

Result:

```text
405 Method Not Allowed
```

This confirmed that the Go server was responding. The GET request was not an accepted method for the login endpoint.

Public API test initially returned:

```text
404 Not Found
```

Nginx configuration inspection revealed Certbot-generated `return 404` blocks.

After correcting the API reverse proxy and reloading Nginx, the issue was resolved.

---

## 13. Useful Operational Commands

| Operation | Command |
|---|---|
| Start backend | `sudo systemctl start floato` |
| Stop backend | `sudo systemctl stop floato` |
| Restart backend | `sudo systemctl restart floato` |
| Backend status | `sudo systemctl status floato` |
| Backend logs | `sudo journalctl -u floato -f` |
| Nginx status | `sudo systemctl status nginx` |
| Nginx test | `sudo nginx -t` |
| Nginx reload | `sudo systemctl reload nginx` |
| Check port 8080 | `sudo ss -lntp \| grep 8080` |
| Check certificates | `sudo certbot certificates` |

---

## 14. Future Backend Deployment Procedure

The following is the basic deployment sequence:

```bash
cd /opt/floato/app

git pull origin main

go mod download

GOOS=linux GOARCH=amd64 go build \
-o floato-server.new ./cmd

sudo systemctl stop floato

sudo install -m 755 floato-server.new floato-server

sudo systemctl start floato

sudo systemctl status floato
```

Build the new binary before stopping the existing service. This avoids taking down the running application if compilation fails.

For a stronger deployment process, add health checks and automatic rollback if the new binary fails to start.

## 15. Future Frontend Deployment Procedure

```bash
cd /var/www/floato/app

git pull origin main

npm install

npm run build -- --mode staging
```

Nginx serves the generated `dist/` directory. A reload is generally unnecessary when only static files have changed, provided the build was completed in the configured document root.

---

## 16. Remaining Deployment Checklist

The following should be completed or verified before considering staging fully validated.

- [ ] Test login API using POST through Postman.
- [ ] Verify JWT access-token generation.
- [ ] Verify JWT public-key validation.
- [ ] Confirm CORS allows `https://stg.floatohealth.com`.
- [ ] Verify frontend-to-backend API communication.
- [ ] Verify database connectivity.
- [ ] Verify payment gateway staging credentials and webhooks.
- [ ] Verify SSL certificate renewal.
- [ ] Verify Nginx and Floato start automatically after a server reboot.
- [ ] Replace the root systemd service user with a dedicated non-root account.
- [ ] Configure automated deployment and rollback.
- [ ] Confirm backups and application monitoring.

---

**Deployment milestone:** Floato's Go backend is running as a systemd service, the React/Vite frontend has been built for staging, SSL certificates have been configured, and the API domain has been connected to the backend through Nginx reverse proxy.