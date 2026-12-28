# Security and privacy

Use this demo on a trusted, single-user computer. The supplied launch commands bind to IPv4 loopback. **Anyone who can reach the services can use them.** There is no login or access control. The Go API uses user 1 and ignores `X-User-ID`. Other processes and accounts on this computer may read or change the library, trigger network requests and spend API credits.

Keep the UI, preview server, API and AI service on loopback. The UI proxies API requests, so sharing the UI also shares the library. Avoid public tunnels, port forwarding and shared hosts. Browser origin restrictions do not authenticate callers.

## Network and storage

- Local hosting still involves outbound requests. Website discovery, refreshes and OPML imports can cause the backend to fetch URLs reachable from your computer. Use trusted sources and check imports for private addresses and embedded credentials.
- Search and Discover send queries to Tavily. AI Feed can send topics and retrieved material to Anthropic and Tavily. Avoid sensitive inputs. Stop the optional service when unused.
- Keep the SQLite database, backups, subscription exports, logs and environment files private. They can contain reading history, search terms or credentials. Never put provider keys in frontend configuration.

## Reporting a problem

Use a private channel to contact the maintainer. Include the affected revision and steps to reproduce with synthetic data. Keep keys, private feed addresses and database contents out of public issues.
