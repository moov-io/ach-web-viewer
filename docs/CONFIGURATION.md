<!-- generated-from:06a7eb50ee0171a2db8c865ec4dc51334a5b84d4afc551199e1a8048e78fa69c DO NOT REMOVE, DO UPDATE -->
# ACH Web Viewer
**[Purpose](README.md)** | **Configuration** | **[Running](RUNNING.md)**

---

## Configuration
Custom configuration for this application may be specified via an environment variable `APP_CONFIG` to a configuration file that will be merged with the default configuration file. The environment variable `APP_CONFIG_SECRETS` names a second file that is merged the same way. Use it for secrets such as key passwords.

- [Default Configuration](../configs/config.default.yml)
- [Docker Configuration](../configs/config.docker.yml)
- [Example Configuration](../examples/config.yml)
- [Config Source Code](../pkg/service/model_config.go)

### Full Configuration

This file lists every field. The values are examples. Replace the values that are marked as placeholders. Delete the sources and fields that you do not use, because a source that can not start stops the server.

```yaml
ACHWebViewer:
  Servers:
    Public:
      BasePath: "/ach"
      Bind:
        Address: ":8585"
    Admin:
      Bind:
        Address: ":9595"
      # /debug/pprof is off unless Enabled is true
      Pprof:
        Enabled: false

  Telemetry:
    ServiceName: "ach-web-viewer"

  # Formatting for ACH files
  Display:
    Format: "human-readable"
    Masking:
      AccountNumbers: true
      Names: false
      CorrectedData: true
      PrettyAmounts: false
    HelpfulLinks:
      Corrections: "https://moov-io.github.io/ach/changes/"
      Returns: "https://moov-io.github.io/ach/returns/"

  Sources:
    # Files in a directory on this machine
    - id: "mergable"
      labels:
        status: "pending"
      filesystem:
        paths:
          - "./testdata/"

    # Files from an ACHGateway service (placeholder endpoint and shard)
    - id: "achgateway"
      ACHGateway:
        endpoint: "http://localhost:9494"
        timeout: "10s"
        shards:
          - "testing"

    # Encrypted files in a Google Cloud Storage bucket (placeholder bucket, path and key file)
    - id: "audittrail"
      bucket:
        url: "gs://ach-audittrail/"
        paths:
          - "files"
      encryption:
        gpg:
          files:
            - keyFile: "/conf/keys/audittrail.priv"
              keyPassword: "secret"
```

### Servers

Field | Default | Description
----- | ------- | -----------
`Servers.Public.Bind.Address` | `:8585` | Address of the web pages and the JSON API.
`Servers.Public.BasePath` | none | Path prefix of the web pages and the JSON API, for example `/ach`. With no value they are served from `/`.
`Servers.Admin.Bind.Address` | `:9595` | Address of the admin server. It serves `/metrics`, `/live` and `/ready`. It serves `/debug/pprof` only when `Servers.Admin.Pprof.Enabled` is `true`.
`Servers.Admin.Pprof.Enabled` | `false` | Set to `true` to serve `/debug/pprof` on the admin server. It is off when `Servers.Admin.Pprof` is not set. Set `Servers.Admin.Pprof.Secret` to require a bearer token for `/debug/pprof`.

ACH Web Viewer does not have authentication or TLS. Read the [Security notes](RUNNING.md#security) before you run it.

### Telemetry

Field | Description
----- | -----------
`Telemetry.ServiceName` | Name of this service in traces.
`Telemetry.Stdout` | Set to `true` to write traces to the standard output.
`Telemetry.OpenTelemetryCollector.Host` and `.TLS` | Send traces to an OpenTelemetry collector.
`Telemetry.Honeycomb.URL` and `.Team` | Send traces to Honeycomb.

### Display

Field | Default | Description
----- | ------- | -----------
`Display.Format` | `human-readable` | How ACH files are shown.
`Display.Masking.AccountNumbers` | `false` | Hide account numbers, except for the last 4 digits.
`Display.Masking.Names` | `false` | Hide individual names. Words with more than 3 characters keep their first 2 characters.
`Display.Masking.CorrectedData` | `false` | Hide the corrected data of change entries (Addenda98).
`Display.Masking.PrettyAmounts` | `false` | Show amounts in dollars with 2 decimal places, for example `12.50`. This does not hide values.
`Display.HelpfulLinks.Corrections` | none | Link to the change and correction codes on the file page.
`Display.HelpfulLinks.Returns` | none | Link to the return codes on the file page.

Masking is applied to ACH files. Other file types, such as FedACH reports, are shown as they are. Nothing is masked by default.

### Sources

Each source has an `id` and one of `filesystem`, `ACHGateway` or `bucket`. The files of all sources are shown on the same page. At least one source is required. The server stops at startup with an error when no sources are configured.

Set `labels` to a map of strings to label every file from a source. For example, use `status: "pending"` for one source and `status: "uploaded"` for another. The configuration loader lowercases label names. The viewer shows labels next to each filename and in the file metadata. If a label matches a file field, even with different capitalization, the metadata table shows only the file value.

`GET {BasePath}/files` includes the labels in each file's `Labels` object. It omits `Labels` when no labels are configured.

If the viewer can not read one source, the file list shows an error for all sources. Make sure each source in the configuration can be reached.

The viewer reads files with these extensions: `.ach`, `.txt`, `.json` (ACH files) and `.ack` (FedACH acknowledgements). It also lists `.adv`, `.crf`, `.eod` and `.xml` files (other FedACH reports). These files are not parsed yet, and the file page says that they are not supported yet. A filesystem source does not list hidden files (names that start with `.`), hidden directories, and files with other extensions.

#### Filesystem

Field | Description
----- | -----------
`filesystem.paths` | List of directories. All files inside the directories and their subdirectories are shown. A path can be absolute (for example `/data/`) or relative to the directory the server is started in.

#### ACHGateway

Field | Description
----- | -----------
`ACHGateway.endpoint` | URL of the ACHGateway service. Required.
`ACHGateway.timeout` | Time to wait for ACHGateway to answer. The default is `10s`.
`ACHGateway.shards` | List of shard names to read files from.

#### Bucket

Field | Description
----- | -----------
`bucket.url` | URL of the bucket. Only Google Cloud Storage URLs (`gs://bucket-name/`) are supported. The server needs [Google Cloud credentials](https://cloud.google.com/docs/authentication/application-default-credentials), for example the `GOOGLE_APPLICATION_CREDENTIALS` environment variable.
`bucket.paths` | List of paths in the bucket to show files from.
`encryption.gpg.files` | List of GPG private keys to decrypt files with. Each item has a `keyFile` and a `keyPassword`. The server tries each key until one works.
`encryption.gpg.keyFile` and `keyPassword` | Deprecated. Use `encryption.gpg.files`.

---
**[Next - Running](RUNNING.md)**
