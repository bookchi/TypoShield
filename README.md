# TypoShield

TypoShield detects potential typosquatting packages in internal registries.
It currently supports NPM and PyPI through a plugin architecture and can be
extended to other ecosystems such as Maven, Go and CocoaPods.

## Architecture

```mermaid
flowchart TD
    subgraph Registry Plugins
        NPMPlugin
        PyPIPlugin
        MavenPlugin
        GoPlugin
        CocoaPodsPlugin
    end
    subgraph Core
        InternalInventory
        Fetcher
        SimilarityEngine
        PolicyEngine
        ResponseEngine
    end
    subgraph Integrations
        Alerting
        Ticketing
        Dashboard
    end
    NPMPlugin --> Fetcher
    PyPIPlugin --> Fetcher
    MavenPlugin --> Fetcher
    GoPlugin --> Fetcher
    CocoaPodsPlugin --> Fetcher
    InternalInventory --> SimilarityEngine
    Fetcher --> SimilarityEngine
    SimilarityEngine --> PolicyEngine
    PolicyEngine --> ResponseEngine
    ResponseEngine --> Alerting
    ResponseEngine --> Ticketing
    ResponseEngine --> Dashboard
```

- **InternalInventory** maintains the list of approved internal packages.
- **Fetcher** gathers package information from registry plugins.
- **SimilarityEngine** uses the Jaro–Winkler algorithm (from [adrg/strutil](https://github.com/adrg/strutil)) to measure name similarity.
- **PolicyEngine** evaluates similarity scores against configurable thresholds.
- **ResponseEngine** triggers alerts, ticket creation and dashboard reporting via APIs.

Notifications are currently printed to stdout. API hooks for bot notifications,
list and report pages, and ticket creation are prepared for future expansion.

## Usage

1. Populate `internal_packages.txt` with internal package names.
2. Build and run:
   ```bash
   go build && ./typoshield
   ```

This will output any detected typosquatting packages based on sample data.

