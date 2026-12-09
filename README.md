# Kargo in Action: companion code

Example YAML and configuration from **_Kargo in Action: Continuous promotion for Kubernetes_** (Manning), by Ken Cochrane, Jesse Suen, and Kent Rancourt. Examples are organized by chapter and match the listings in the book.

> **MEAP note:** the book is in early access and under active development. The chapter 3 and 4 examples match the current manuscript; later-chapter examples are still being finalized.

## Layout

| Folder | Chapter |
|---|---|
| [`ch03/`](ch03) | Ch 3, Getting started with Kargo (install + first promotion) |
| [`ch04/`](ch04) | Ch 4, Modeling your delivery: Warehouses, Freight, and pipelines |
| [`ch05/`](ch05) | Ch 5, Promoting safely: automatic, manual, and recoverable |
| [`ch07/`](ch07) | Ch 7, Scaling Kargo across services and teams |
| [`appendix-a/`](appendix-a) | Appendix A, Kargo resource reference |
| [`appendix-b/`](appendix-b) | Appendix B, Built-in promotion step reference |

Chapters 1, 2, 6, 8, 9, and 10 are conceptual or narrative and have no standalone code.

## Running the examples

The getting-started walkthrough in chapter 3 promotes the sample application **demo-app** through a GitOps repository that Argo CD reconciles. It uses these companion repositories:

- **[demo-app](https://github.com/kargobook/demo-app)**: the sample application image (`ghcr.io/kargobook/demo-app`)
- **[demo-gitops](https://github.com/kargobook/demo-gitops)**: the GitOps configuration repository Kargo writes to and Argo CD syncs

Later chapters also reference the **[payments-api](https://github.com/kargobook/payments-api)** and **[auth-service](https://github.com/kargobook/auth-service)** sample services for multi-service examples.

The chapter 4 Helm chart and multi-artifact examples subscribe to a small demo-app chart published as an OCI artifact at `oci://ghcr.io/kargobook/charts/demo-app`. Its source lives in [`charts/demo-app/`](charts/demo-app); it is published with:

```sh
helm package charts/demo-app
helm push demo-app-<version>.tgz oci://ghcr.io/kargobook/charts
```

You will need a Kubernetes cluster with Argo CD and Kargo installed; chapter 3 covers the full installation.

## VERIFIED vs UNVERIFIED

Every example file's header carries a `# Status:` marker. `VERIFIED` means CI
(`.github/workflows/verify.yml`) applied the file to a real, pinned Kargo
install with `kubectl apply --dry-run=server` and the API accepted it.
`UNVERIFIED` means nobody has done that yet, and `PRE-RELEASE` means the
feature the file demonstrates hasn't shipped. A file may be promoted from
`UNVERIFIED` to `VERIFIED` only by a CI run, never by hand: if you fix an
example, let the workflow re-verify it before flipping the marker.

## Feedback

Found a problem with an example? Please open an issue. Book feedback goes through the Manning liveBook forum.
