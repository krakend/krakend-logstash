# krakend-logstash

Formats KrakenD logs as JSON that Logstash and other log pipelines can ingest directly.

- **Powers:** [Logging in JSON (Logstash)](https://www.krakend.io/docs/logging/logstash/) in KrakenD Community Edition and Enterprise
- **Config namespace:** `telemetry/logstash`
- **Go module:** `github.com/krakend/krakend-logstash/v3`

> [!NOTE]
> **Using KrakenD?** You don't need this repository. The component is already built into the KrakenD binary: configure it as the [documentation](https://www.krakend.io/docs/logging/logstash/) explains.

## For Go developers

This is a component for the [Lura Project](https://luraproject.org/), the open source framework KrakenD is built on. To use it in your own Lura-based gateway:

```bash
go get github.com/krakend/krakend-logstash/v3
```

## Contributing

Bug reports and pull requests are welcome in this repository. For questions about using KrakenD, see the [documentation](https://www.krakend.io/docs/) or open an issue in [KrakenD CE](https://github.com/krakend/krakend-ce/issues).

## License

Apache 2.0. See [LICENSE](LICENSE).
