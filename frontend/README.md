# SMSC Control Center Frontend

This lightweight React single-page application provides an operator dashboard for the high-throughput SMSC/USSD gateway. It visualizes key KPIs, firewall rules, and partner onboarding metrics, and is designed to integrate with the backend APIs exposed by the Go services.

## Getting Started

```bash
cd frontend
npm install
npm run dev
```

The dev server runs on http://localhost:3000 and proxies `/api` calls to the backend management API.

## Screens

- **Throughput Monitor** – Live TPS, queue depth, and health indicators.
- **Firewall Insights** – Policy summary, quick rule creation, and anomaly counts.
- **Tenant Overview** – Partner management highlights and service status.

Extend the mock data fetchers in `src/App.tsx` to connect to the backend metrics and rule APIs when available.

