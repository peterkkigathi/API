# Monitoring Setup (Prometheus + Grafana)

This guide explains how to run Prometheus and Grafana locally and connect them to your API for monitoring.

---

## 1. Start Your API

Make sure your API is already running and serving metrics at:

```
http://localhost:9090/metrics
```

This endpoint is automatically created by the system.

---

## 2. Create `prometheus.yml`

Inside your project directory, create a file named,, ONLY DO THIS IF THERE'S NO SIMILAR FILE AT THAT LOCATION 

```
prometheus.yml
```

Paste this:

```yaml
global:
  scrape_interval: 5s

scrape_configs:
  - job_name: "contextalarm-api"
    static_configs:
      - targets: ["host.docker.internal:9090"]
```

---

## 3. Start Prometheus (Docker)

Run:

```sh
docker run -d \
  --name prometheus \
  -p 9091:9090 \
  --add-host=host.docker.internal:host-gateway \
  -v $(pwd)/prometheus.yml:/etc/prometheus/prometheus.yml \
  prom/prometheus
```

Prometheus UI will be available at:

```
http://localhost:9091
```

---

## 4. Start Grafana (Docker)

Run:

```sh
docker run -d \
  --name grafana \
  -p 3000:3000 \
  grafana/grafana
```

Grafana UI URL:

```
http://localhost:3000
```

Login:

- Username: **admin**
- Password: **admin** (you will be asked to change it)

---

## 5. Add Prometheus as a Data Source in Grafana

1. Open Grafana: http://localhost:3000  
2. Go to **Connections → Data Sources**  
3. Click **Add data source**  
4. Select **Prometheus**  
5. Set the URL:

```
http://host.docker.internal:9091
```

6. Click **Save & Test**  
7. It should show **Data source is working**

---

## 6. Create Dashboards

You can now create dashboards with metrics such as:

- `http_requests_total`
- `http_request_duration_seconds`
- `process_cpu_seconds_total`
- `go_goroutines`
- `go_memstats_alloc_bytes`

To create a dashboard:

1. Go to **Dashboards**
2. Click **New**
3. Choose **Add visualization**
4. Select **Prometheus** as the data source
5. Enter your query

---

## 7. Stopping Everything

To stop containers:

```sh
docker stop prometheus grafana
```

To remove containers:

```sh
docker rm prometheus grafana
```

---

## Done!

Your monitoring stack (Prometheus + Grafana) is fully connected to your API and ready for use.
