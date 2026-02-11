# 🐞 Debugging Notes – Broken Log Processor Container

## 📌 Overview

This document describes the investigation and resolution of a failing container image named `broken-log-demo`.

The container was exiting immediately after startup due to a missing required file.

---

# 1️⃣ Image Build

## Build Command

```bash
podman build -t broken-log-demo .
```


## Result

    Image built successfully.

    Some capability warnings appeared during build.

    Warnings did not affect functionality.

# 2️⃣ Running the Container (Failure Scenario)
Run Command
```
podman run --name broken-app broken-log-demo
```
Observed Output
```
Starting log processor...
ERROR: Log file not found at /data/app-logs.json
```
Container Status Check
```
podman ps -a
```
Result:

    Container exited immediately after execution.

# 3️⃣ Log Investigation
Command
```
podman logs broken-app

Log Output

Starting log processor...
ERROR: Log file not found at /data/app-logs.json
```
Analysis

The application expects a file at:

/data/app-logs.json

The container exits because this file does not exist.
# 4️⃣ Exec Attempt
Command
```
podman exec -it broken-app sh
```
Result

Error: can only create exec sessions on running containers

Explanation

The container had already exited due to the missing file error.
podman exec works only on running containers.

# 5️⃣ Root Cause

The container expected a dataset file at:

/data/app-logs.json

However:

    No volume was mounted.

    The required file did not exist inside the container.

    The application terminated due to unmet dependency.

Root Cause Type

Runtime configuration issue — Missing volume mount.

# 6️⃣ Fix Implementation
Step 1: Create Required Dataset on Host
```
mkdir -p datasets/logs
echo '{"status":"ok"}' > datasets/logs/app-logs.json
```
Step 2: Run Container with Correct Volume Mount
```
podman run -d \
  --name fixed-app \
  -v $(pwd)/datasets/logs:/data:ro \
  broken-log-demo
```
Explanation

    -v $(pwd)/datasets/logs:/data:ro

    Mounts host directory into container /data

    :ro ensures read-only access (best practice)

7️⃣ Verification
Check Logs
```
podman logs fixed-app
```

Output
```
Starting log processor...
Log file found!
{"status":"ok"}
```

