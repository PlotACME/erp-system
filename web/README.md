# ACME-ERP web

The ERP UI is a React 19 and Radix UI application built with Vite. It follows
the ERP Layout wireframe: a header, a left sidebar and a body workspace, with
an orange primary colour and clear, minimalist styling.

## Commands

```bash
npm ci
npm run dev      # Vite dev server, proxies /api to localhost:3000
npm run build    # type-check and produce dist/
npm run lint     # oxlint
npm run check    # tsc + oxlint
npm test         # vitest
```

Routes: overview, products, product families, orders, order detail and team.
All routes except `/login` require a bearer token, which is stored by the
authentication context after signing in through the Authentication function.
