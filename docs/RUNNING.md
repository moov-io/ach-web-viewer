<!-- generated-from:5eaae48b1b4eacced51fe9c8a724bf608d4c39edfb4a2fa3df458b8a7ea5e763 DO NOT REMOVE, DO UPDATE -->
# ACH Web Viewer
**[Purpose](README.md)** | **[Configuration](CONFIGURATION.md)** | **Running**

---

## Running

### Getting Started

The server needs at least one source. It stops at startup with an error when no sources are configured. When it runs, it serves on `:8585`. The admin server serves on `:9595` with `/metrics` (Prometheus format), `/live` and `/ready`.

Set `APP_CONFIG` to a config file with a source. This `config.yml` shows the ACH files in `/path/to/ach/files`:

```yaml
ACHWebViewer:
  Sources:
    - id: "odfi"
      filesystem:
        paths:
          - "/path/to/ach/files/"
```

Start the server with one of the methods below, then open [http://localhost:8585/](http://localhost:8585/). Files are shown by the time they were last modified. Only the last 7 days are listed at first. See [Views](#views) to change the dates.

### Security

ACH Web Viewer has no authentication and does not use TLS. Anyone who can reach the server can read the file names, names, account numbers and amounts of every file in its sources.

- Do not expose the server to the internet.
- Put an authenticating reverse proxy (with TLS) in front of the public port (`:8585`).
- Bind the servers to a private address with `Servers.Public.Bind.Address` and `Servers.Admin.Bind.Address`, for example `127.0.0.1:8585`.
- Hide sensitive values with the [`Display.Masking` options](CONFIGURATION.md#display). Nothing is masked by default.
- The admin server serves `/debug/pprof` only when `Servers.Admin.Pprof.Enabled` is `true`. If you turn it on, set `Servers.Admin.Pprof.Secret` and keep the admin port private.

### Docker image

Download [our docker image `moov/ach-web-viewer`](https://hub.docker.com/r/moov/ach-web-viewer/) from Docker Hub. Use the tag of a [release](https://github.com/moov-io/ach-web-viewer/releases) so the version does not change when you restart.

Mount the directory of files on `/data` and the directory of the configuration on `/configs`. The [Docker configuration](../configs/config.docker.yml) shows the files in `/data`.

```
docker run -p 8585:8585 -p 9595:9595 \
  -v /path/to/ach/files:/data \
  -v ${PWD}/configs:/configs \
  --env APP_CONFIG="/configs/config.docker.yml" \
  moov/ach-web-viewer:<version>
```

Open [http://localhost:8585/](http://localhost:8585/).

#### Container user and file permissions

The container runs as `root`. The files on the host keep their owner and mode when you mount them. The `root` user can read all files, also files with mode `0600`.

You can run the container as a different user, for example with `docker run --user 1000:1000`. That user must be able to read the mounted files and directories. A file with mode `0600` can be read only by its owner.

- If the user can not read a directory, the viewer does not show the files in it. The server log then has a warning that it can not read the directory.
- If the user can read a directory but can not read a file in it, the viewer shows the file in the list. When you open the file, the page shows "permission denied".

### Docker Compose

The [docker-compose.yml](../docker-compose.yml) in this repository builds the image and runs it with the same ports, volumes and `APP_CONFIG` as the `docker run` command above. It shows the ACH files in the `data` directory of the repository, with the [Docker configuration](../configs/config.docker.yml).

```
docker compose up --build
```

Copy ACH files into `data/` and open [http://localhost:8585/](http://localhost:8585/). Use `docker compose down` to stop it.

### Release binaries

Download the binary for your platform from the [releases page](https://github.com/moov-io/ach-web-viewer/releases), set `APP_CONFIG` to your configuration and start it.

```
APP_CONFIG=./config.yml ./ach-web-viewer-linux-amd64
```

### Local Development

`make install` runs `go mod tidy` to download the Go modules:

```
make install
```

Update code and run the server locally.

```
make run
```

**Suggested** Run the web viewer with an example directory. View [the examples in your browser](http://localhost:8585/ach/?startDate=2020-01-01).

```
APP_CONFIG=./examples/config.yml go run ./cmd/ach-web-viewer
```

## Views

The web pages and the JSON API are served under `Servers.Public.BasePath`. The examples use `/ach`. With no `BasePath` they are served from `/`.

| Path | Description |
|------|-------------|
| `{BasePath}/` | List the files of all sources |
| `{BasePath}/sources/{id}/{path}` | Show one file. `{id}` is the source `id` and `{path}` is the path from the list. |
| `{BasePath}/files` | List the files of all sources as JSON |

The list shows the files that were last modified in a date range. The default range is the last 7 days. Use these query parameters to change it. The dates are `YYYY-MM-DD`.

- `startDate` and `endDate`: the first and last day to show, for example `?startDate=2020-01-01&endDate=2020-02-01`.
- `pattern`: only show the files with this text in the file name (not case sensitive).

A file that is older than the range is not listed, but you can still open it with its URL.

The file page shows why a file can not be shown, for example that it was not found or is not inside a configured source. More details are in the server log.

### Reverse proxy

To serve ACH Web Viewer under a path prefix, for example `/ach/`, keep the prefix in the request that the proxy sends. Set `Servers.Public.BasePath` to the same prefix.

```yaml
ACHWebViewer:
  Servers:
    Public:
      BasePath: "/ach"
```

This nginx configuration keeps the prefix:

```nginx
location /ach/ {
    proxy_pass http://127.0.0.1:8585;
}
```

Do not remove the prefix in the proxy.

- If the proxy removes the prefix and `Servers.Public.BasePath` is `"/ach"`, the requests do not match a route. The pages and the CSS and JavaScript files return 404.
- If the proxy removes the prefix and `Servers.Public.BasePath` is not set, the list page can load. But the CSS and the JavaScript are at paths without the prefix, for example `/static/style.css`. The proxy does not send these paths to ACH Web Viewer, so they return 404. The page is then shown without styles. The "Back" link on the file page also goes to `/`, which is not under the prefix.

### List all files

![](./images/index.png)

### View specific file

![](./images/get-file.png)

### View file with errors

![](./images/get-file-error.png)
