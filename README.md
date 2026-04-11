# DevSphere

DevSphere is an advanced, multi-platform SaaS for automated code-review and deployment.

## Architecture

*   **Core Software (The Brain):** Python-based local agent (`core-agent/`) that analyzes Git repositories for security flaws and performance bottlenecks.
*   **The Web Platform (The Interface):** Next.js/React frontend (`web-dashboard/`) that visualizes repository data using complex D3.js charts. Fully responsive, dark-mode default, real-time updates via WebSockets.
*   **The Plugin (The Bridge):** Chrome Extension/GitHub Plugin (`chrome-extension/`) that injects the analysis directly into the GitHub Pull Request UI.

## Features

*   **Microservices Architecture:** Easily run the entire ecosystem using the provided `docker-compose.yml`.
*   **Modular Design:** Separated frontend, backend, and extension components.
*   **Security:** JWT authentication implemented across all layers.
*   **Testing:** Comprehensive Jest and PyTest unit tests included.

## Getting Started

To start the DevSphere ecosystem using Docker:

```bash
docker-compose up --build
```
