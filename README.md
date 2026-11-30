<!--generated-from:a7c0acbe3a7ca9dfc17cce10dbc48b78cf02ef52afa2cc7a8433e5de79e42e08 DO NOT REMOVE, DO UPDATE -->
moov-io/ach-web-viewer
===

[![GoDoc](https://godoc.org/github.com/moov-io/ach-web-viewer?status.svg)](https://godoc.org/github.com/moov-io/ach-web-viewer)
[![Build Status](https://github.com/moov-io/ach-web-viewer/workflows/Go/badge.svg)](https://github.com/moov-io/ach-web-viewer/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/ach-web-viewer)](https://goreportcard.com/report/github.com/moov-io/ach-web-viewer)
[![Apache 2 licensed](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/ach-web-viewer/master/LICENSE)

ACH Web Viewer is a service that loads and displays lists of ACH Files from various sources on a website.
This allows combining multiple sources of ACH files together for operators to review.

![](./docs/images/index.png)

![](./docs/images/get-file.png)

## Project Status

This project  is actively used in production environments. Please star the project if you are interested in its progress. We are looking for community feedback so please try out our code or give us feedback!

If you believe you have identified a security vulnerability please responsibly report the issue as via email to security@moov.io. Please do not post it to a public issue tracker.

## Getting Started

Download the [docker image](https://hub.docker.com/r/moov/ach-web-viewer), a [release binary](https://github.com/moov-io/ach-web-viewer/releases) or the source code. Start it with a configuration that lists where your files are.

Run the [example config](./examples/config.yml) from the source code:

```
APP_CONFIG=./examples/config.yml go run ./cmd/ach-web-viewer
```

Then open [http://localhost:8585/ach/?startDate=2020-01-01](http://localhost:8585/ach/?startDate=2020-01-01). The file list shows the files that were last modified in the last 7 days unless you set `startDate`.

Run the docker image with a directory of ACH files:

```
docker run -p 8585:8585 -p 9595:9595 \
  -v /path/to/ach/files:/data \
  -v ${PWD}/configs:/configs \
  --env APP_CONFIG="/configs/config.docker.yml" \
  moov/ach-web-viewer:<version>
```

**ACH Web Viewer has no authentication and does not use TLS.** Anyone who can reach it can read the files it shows. Run it on a private network or behind an authenticating proxy. See [Running](docs/RUNNING.md#security) and [Configuration](docs/CONFIGURATION.md) for more.

## Getting Help

 channel | info
 ------- | -------
 [Project Documentation](docs/README.md) | Our project documentation available online.
Twitter [@moov](https://twitter.com/moov)	| You can follow Moov.io's Twitter feed to get updates on our project(s). You can also tweet us questions or just share blogs or stories.
[GitHub Issue](https://github.com/moov-io/ach-web-viewer/issues) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
[moov-io slack](https://slack.moov.io/) | Join our slack channel (`#ach`) to have an interactive discussion about the development of the project.

## Supported and Tested Platforms

- 64-bit Linux (Ubuntu, Debian), macOS, and Windows

## Contributing

Yes please! Please review our [Contributing guide](CONTRIBUTING.md) and [Code of Conduct](https://github.com/moov-io/ach/blob/master/CODE_OF_CONDUCT.md) to get started! Checkout our [issues for first time contributors](https://github.com/moov-io/ach-web-viewer/contribute) for something to help out with.

This project uses [Go Modules](https://github.com/golang/go/wiki/Modules) and uses the version of Go in [go.mod](go.mod) or higher. See [Golang's install instructions](https://golang.org/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/ach-web-viewer/releases/latest) as well. We highly recommend you use a tagged release for production.

### Test Coverage

Improving test coverage is a good candidate for new contributors while also allowing the project to move more quickly by reducing regressions issues that might not be caught before a release is pushed out to our users. One great way to improve coverage is by adding edge cases and different inputs to functions (or [contributing and running fuzzers](https://github.com/dvyukov/go-fuzz)).

## License

Apache License 2.0 See [LICENSE](LICENSE) for details.
