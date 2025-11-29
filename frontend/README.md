# UCaaS Command Center Frontend

This React single-page application sketches the operator cockpit for the Alaris Labs unified communications platform. It surfaces omnichannel messaging, inVoice voice analytics, and firewall intelligence that power Tier-1 customer deployments.

## Getting Started

```bash
cd frontend
npm install
npm run dev
```

Visit http://localhost:3000 to explore the mocked dashboards. Wire the data providers in `src/App.tsx` to the backend observability APIs once available.

## Screens

- **Omnichannel Throughput** – Real-time TPS across SMPP, XMPP, WhatsApp, Instagram, Telegram, Messenger, Viber, and RCS connectors.
- **Firewall & Compliance** – Policy overview with quick authoring for content, geo, and commercial guardrails.
- **Voice & Flexibility Metrics** – inVoice CDR velocity, geo-redundancy status, and Acrobatic Flexibility mode highlights (deployment, payment, service tiers).

The layout is intentionally minimal to accelerate integration with bespoke customer portals or the white-label Alaris Campaign Portal.
