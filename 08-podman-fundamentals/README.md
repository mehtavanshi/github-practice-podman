# 🐳 Podman CSV Product Analyzer

## 📌 Overview

This project demonstrates how to containerize a Go-based CSV batch processing application using **Podman** with a multi-stage build.

The application reads a `products.csv` dataset, processes the records, and outputs:

- ✅ Total number of products
- ✅ Category-wise breakdown
- ✅ Count of malformed rows

This module focuses on Podman fundamentals, container builds, and volume mounting.

---

## 🏗️ Project Structure

```
08-podman-fundamentals/
│
├── app/
│   ├── main.go
│   └── go.mod
│
├── datasets/
│   └── ecommerce/
│       └── products.csv
│
├── Containerfile
└── README.md
```

---

## ⚙️ Technologies Used

- Go
- Podman
- Alpine Linux
- Multi-stage container builds

---

## 🐳 Container Build


After successful build, verify:

```bash
/workspaces/github-practice-podman/08-podman-fundamentals/app (main) $ sudo podman images
REPOSITORY                  TAG          IMAGE ID      CREATED         SIZE
localhost/product-analyzer  v1           4d8f67d2382f  6 minutes ago   10 MB
```
---

## ▶️ Run the Container

Run the application with dataset mounted as a read-only volume:

```bash
sudo podman run \
  -v $(pwd)/datasets/ecommerce:/data:ro \
  localhost/product-analyzer:v1 

Processing products from /data/products.csv
Total products: 500
Category breakdown:
  CAT-5e0a1d2b: 7
  CAT-3bde4776: 10
  CAT-c87a978c: 10
  CAT-60fa0a37: 16

   CAT-40bc34fb: 16
  CAT-e4ba6537: 5
Malformed rows skipped: 0
```
---

## 🔍 Verify Container Execution


```

sudo podman ps -a
CONTAINER ID  IMAGE                          COMMAND     CREATED        STATUS                    PORTS       NAMES
72433c148a7b  localhost/product-analyzer:v1              3 minutes ago  Exited (0) 3 minutes ago              recursing_lewin

```

Exit code `0` confirms successful execution.

---

## 🔐 Security Best Practices Implemented

- ✅ Multi-stage build (small final image)
- ✅ Non-root user inside container
- ✅ Read-only volume mount (`:ro`)
- ✅ Minimal Alpine runtime image

Final image size: ~10MB

---

## 🧠 Concepts Covered

- Podman image building
- Local image tagging (`localhost/`)
- Volume mounting
- Root vs rootless Podman behavior
- Container lifecycle management
- Multi-stage Dockerfile/Containerfile builds

---


## 📚 Learning Outcome

By completing this module, you have:

- Containerized a Go application
- Built optimized production images
- Executed batch processing inside containers
- Mounted external datasets securely
- Verified container lifecycle and logs

---


# 🐳 Podman Multi-Container E-commerce Application (Part 2)

## 📌 Objective

Build a multi-container application using Podman where:

- PostgreSQL runs in one container
- A Go web application runs in another container
- Both communicate over a custom Podman network
- The web app loads CSV data into PostgreSQL
- The web app exposes an HTTP API returning JSON

---

## 🏗️ Architecture

```
Browser / curl
       │
       ▼
[ Web App Container ]
       │
       ▼
[ PostgreSQL Container ]
```

Both containers communicate over a custom network:

```
ecommerce-net
```

The database hostname inside the network is:

```
postgres-db
```

---

## 🌐 Step 1 — Create Custom Network

```bash
sudo podman network create ecommerce-net
```

Verify:

```bash
sudo podman network ls
```

---

## 🗄️ Step 2 — Run PostgreSQL Container

```bash
sudo podman run -d \
  --name postgres-db \
  --network ecommerce-net \
  -e POSTGRES_PASSWORD=secret \
  -e POSTGRES_DB=ecommerce \
  -v postgres-data:/var/lib/postgresql/data \
  docker.io/library/postgres:15
```

### 🔎 Explanation

- `-d` → Run in background (detached mode)
- `--name postgres-db` → Container name (also hostname inside network)
- `--network ecommerce-net` → Connect to custom network
- `-e` → Environment variables (DB config)
- `-v postgres-data:/var/lib/postgresql/data` → Persistent named volume
- `postgres:15` → Official PostgreSQL image

---

## 🌐 Step 3 — Build Web App Container

Inside `webapp/` directory:

```bash
sudo podman build -t your-web-app:v1 .
```

---

## 🚀 Step 4 — Run Web App Container

```bash
sudo podman run -d \
  --name web-app \
  --network ecommerce-net \
  -p 8080:8080 \
  -v $(pwd)/datasets/ecommerce:/data:ro \
  localhost/your-web-app:v1
```

### 🔎 Explanation

- `-d` → Run in background
- `--name web-app` → Container name
- `--network ecommerce-net` → Connect to same network as DB
- `-p 8080:8080` → Map host port to container port
- `-v $(pwd)/datasets/ecommerce:/data:ro` → Mount CSV data (read-only)
- `localhost/your-web-app:v1` → Local image reference

---
```
sudo podman ps
CONTAINER ID  IMAGE                          COMMAND     CREATED         STATUS         PORTS                   NAMES
84e1debfec45  docker.io/library/postgres:15  postgres    14 minutes ago  Up 14 minutes                          postgres-db
89208bfb9c2b  localhost/your-web-app:v1                  18 seconds ago  Up 18 seconds  0.0.0.0:8080->8080/tcp  web-app
```

```
@mehtavanshi ➜ /workspaces/github-practice-podman/08-podman-fundamentals/webapp (main) $ sudo podman images
REPOSITORY                  TAG          IMAGE ID      CREATED            SIZE
localhost/your-web-app      v1           5150fea1442c  2 minutes ago      17.4 MB
localhost/product-analyzer  v1           4d8f67d2382f  About an hour ago  10 MB
<none>                      <none>       d94c60374105  About an hour ago  263 MB
<none>                      <none>       b98c28f441e3  About an hour ago  227 MB
<none>                      <none>       07fce418dbbf  About an hour ago  233 MB
docker.io/library/golang    1.25-alpine  2677ed46f77c  6 days ago         227 MB
docker.io/library/postgres  15           7a1c59bcd56a  8 days ago         452 MB
docker.io/library/alpine    3.19         83b2b6703a62  4 months ago       7.7 MB
```

## 🧪 Test the Application

```bash
@mehtavanshi ➜ /workspaces/github-practice-podman/08-podman-fundamentals (main) $ curl http://localhost:8080/products
[{"category":"CAT-c686caed","name":"Seat Ultra","product_id":"PROD-35971096"},{"category":"CAT-5e0a1d2b","name":"Image Mini","product_id":"PROD-598d3766"},{"category":"CAT-3549fc63","name":"College Pro","product_id":"PROD-5999c674"},{"category":"CAT-fee84b4e","name":"One Max","product_id":"PROD-30c1f68b"}...]

```
---
# Part 4: Multi-Container Setup with Podman

## Objective
Run a multi-container application consisting of:
- PostgreSQL database
- Web application
- Custom network
- Persistent volume

---

## docker-compose.yml

```yaml
services:
  db:
    image: docker.io/library/postgres:15
    environment:
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: ecommerce
    volumes:
      - postgres-data:/var/lib/postgresql/data
    networks:
      - app-network

  web:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./datasets/ecommerce:/data:ro
    depends_on:
      - db
    networks:
      - app-network

volumes:
  postgres-data:

networks:
  app-network:


