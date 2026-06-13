# API Gateway - built from scratch in Go

A minimal, production-structured API Gateway designed to be the single entry point for your microservices architecture. It handles routing, request forwarding, and response streaming with high performance and zero external dependencies beyond the YAML parser.

---

## System Design

![API Gateway Architecture](./systemd.png)

### Architecture

The system is designed with a modular pipeline that processes every request:

1.  **Listener**: The entry point that accepts incoming HTTP/HTTPS requests.
2.  **Middleware (Modular Design)**: While our current implementation skips this to stay lightweight, the system is designed to allow pluggable layers for Auth, Rate Limiting, and Logging before it reaches the router.
3.  **Router**: Responsible for matching the incoming request path against the defined routing rules.
4.  **Route Table**: An optimized in-memory lookup table that maps path patterns to target service URLs.
5.  **Reverse Proxy**: The final component that forwards the request to the upstream service, receives the response, and pipes it back to the client.

---

## How it Works

The gateway operates in a continuous loop designed for maximum efficiency:

*   **Configuration Loading**: At startup, it reads `config/routes.yaml` to build a deterministic routing table.
*   **Request Matching**: For every request, the router performs an exact match search followed by a wildcard match (first registered rule wins).
*   **Streaming Proxy**: Instead of buffering data in memory, the gateway uses `io.Copy` to pipe bytes directly between the client and the backend. This applies to both the request body and the response body, allowing it to handle large payloads with minimal RAM.
*   **Response Handling**: The reverse proxy captures the status code and headers from the upstream service and writes them back to the client before streaming the body, ensuring a transparent proxying experience.
*   **Connection Pooling**: Uses a tuned HTTP transport to reuse TCP connections to upstream services, reducing latency by avoiding repeated handshakes.
*   **Graceful Shutdown**: Listens for OS signals (SIGINT/SIGTERM) to allow in-flight requests to finish before stopping.

---

## Use Cases

*   **Unified Entry Point**: Consolidate multiple services under a single public URL.
*   **Service Decoupling**: Move or rename services without affecting the client.
*   **Standardized Headers**: Automatically inject `X-Forwarded` headers for upstream observability.
*   **Ready for Middleware**: Designed to easily plug in Auth or Rate Limiting in the future.

---

## License

MIT
