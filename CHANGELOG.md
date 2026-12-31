## v0.16.5 (Released 2026-12-31)

BUG FIXES

- filelist: log a warning when a filesystem source directory is missing or can not be read
- filelist: do not list hidden files, hidden directories and files with an extension that the viewer does not support
- filelist: set the file size of filesystem entries in the file list
- web: return 400 and a clear error when `startDate` or `endDate` is not valid
- web: do not show the source ID two times in the path of a file
- api: return `application/json` as the content type of `GET {BasePath}/files`

IMPROVEMENTS

- docs: add a reverse proxy example that keeps the path prefix
- docs: describe the container user and the file permissions on the host
- docs: correct the description of `make install` and add the `.adv`, `.crf`, `.eod` and `.xml` extensions
- build: do not use `-it` in `make docker-run`, so it works without a TTY
- git: ignore files that are copied into `data/`, but keep `data/.placeholder`

BUILD

- Update `github.com/moov-io/ach` to v1.72.4 (#431)
- Update `github.com/moov-io/base` to v0.69.4 and other Go dependencies (#426)
- Update GitHub Actions workflow dependencies (#425)

## v0.16.4 (Released 2026-12-24)

BUILD

- Update `github.com/moov-io/ach` to `v1.72.2` (#421, #422)
- Update `github.com/moov-io/iso3166` to `v0.6.1` (#421)
- Update `github.com/moov-io/fedach` to `v0.3.3` (#423)

## v0.16.3 (Released 2026-12-23)

BUILD

- Update `github.com/moov-io/ach` to `v1.72.0` (#419)
- Update `github.com/moov-io/base` to `v0.69.3` (#420)
- Update `github.com/moov-io/cryptfs` to `v0.14.0` (#419)
- Update `github.com/moov-io/fedach` to `v0.3.2` (#420)
- Update `gocloud.dev` to `v0.51.0` (#417)
- Update dependencies (#415, #419)
- Update GitHub Actions workflow dependencies (#418)

## v0.16.2 (Released 2026-12-17)

BUILD

- Update `github.com/moov-io/ach` to v1.71.2 (#414)

## v0.16.1 (Released 2026-12-15)

BUILD

- Update dependencies: moov-io/ach v1.71.1 (#413), moov-io/base v0.69.1 and moov-io/fedach v0.3.1 (#412)

## v0.16.0 (Released 2026-12-10)

IMPROVEMENTS

- Show hover titles for return and correction codes in the web UI (#410)
- Remove the deprecated `PreferServerCipherSuites` TLS setting. Go ignores this setting, so the behavior does not change (#408)

BUILD

- Update dependencies: opentelemetry-go (#403), gocloud.dev (#404), and golang.org/x/text (#409)
- Update `github.com/moov-io/ach` to v1.70.1 (#402)
- Update the moov-io modules: ach v1.71.0, base v0.69.0, cryptfs v0.13.0, and iso4217 v0.5.1

## v0.15.0 (Released 2026-12-02)

ach-web-viewer now stops at startup when no sources are configured, instead of starting with nothing to show. `/debug/pprof` is now off unless you enable it in the config.

The `docker-compose.yml` file of the repository now has an ach-web-viewer service, and the Docker Hub `latest` tag moves only for releases that are not pre-releases.

BUG FIXES

- fix: turn off /debug/pprof unless it is enabled in the config (#399)
- fix: stop at startup when no sources are configured (#398)

BUILD

- build: add an ach-web-viewer service to docker-compose.yml (#400)
- ci: push the Docker Hub latest tag only for a release that is not a pre-release (#401)
- Update the Go dependencies to their latest versions, including `moov-io/ach` v1.70.0, `moov-io/base` v0.68.4, `moov-io/cryptfs` v0.12.2 and `moov-io/fedach` v0.3.0

## v0.14.1 (Released 2026-11-30)

This release opens files under an absolute filesystem path (for example `/data/` in Docker), shows why a file page fails, and shuts down cleanly on SIGTERM. The docs cover self-hosting, security, and the full configuration.

BUG FIXES

- Files under an absolute source path open on the file page. The web link drops the leading slash, and `GetFile` also tries the path as an absolute path. The file must stay inside a configured path (#396)
- The file page shows why the file is not shown (not found, invalid path, unknown source, permission denied, or a parse error) and returns a matching HTTP status. Server paths stay in the log (#396)
- `SIGTERM` and `SIGINT` are logged at the info level and ignore `http.ErrServerClosed` (#396)
- `make dist` sets the version on release binaries. The server logs a warning when no sources are configured (#396)
- `configs/config.docker.yml` had the `ACHWebViewer:` key on the same line as a comment, so Docker ignored the full config. The key is on its own line, with a `/data` source (#397)

IMPROVEMENTS

- The README and `docs/RUNNING.md` show `docker run`, release binaries, ports `:8585` (web) and `:9595` (admin), and that the viewer has no authentication or TLS. `docs/CONFIGURATION.md` lists every field, masking, filesystem, ACHGateway, and `gs://` bucket sources (#397)

BUILD

- Update `github.com/moov-io/ach` from v1.68.0 to v1.69.1 (#390, #391, #393)
- Update `github.com/moov-io/cryptfs` from v0.11.1 to v0.12.1 (#389, #393)
- Update `github.com/moov-io/base` from v0.68.2 to v0.68.3 (#393)
- Update `cloud.google.com/go/storage` from v1.71.0 to v1.71.1 (#395)

## v0.14.0 (Pre-release, Released 2026-11-16)

BUILD

- ci: publish linux/amd64 and linux/arm64 docker tags (#387)
- Update dependencies (#380, #381, #382, #383, #384, #385, #386)

## v0.13.3 (Pre-release, Released 2026-11-03)

BUILD

- Update `github.com/moov-io/ach` to v1.68.0. The ACH writer encodes Nacha records as ISO-8859-1 (#378)
- Update dependencies (#367 to #377)

## v0.13.2 (Released 2026-10-12)

IMPROVEMENTS

- Operators can disable Go pprof on the admin server with `Servers.Admin.Pprof.Enabled: false`. When the pprof config is not set, pprof stays on, as before (#366)
- Limit `GetFile` of filesystem sources to the configured roots (#334)

BUILD

- Update `golang.org/x/net` to v0.60.0

## v0.13.1 (Released 2026-08-13)

BUG FIXES

- fix: parse EBCDIC FedACH ACK files after GPG unwrap

## v0.13.0 (Released 2026-08-13)

ADDITIONS

- Show FedACH FAHK/ACK (`.ack`) reports in the same list and file viewer as ACH files
- Parse files through a format registry, so more FedACH report types can be added later
- Known FedACH types that are not implemented (`.adv`, `.crf`, `.eod`, `.xml`) are shown as pending, not as unknown

BUILD

- feat: display FedACH FAHK/ACK reports alongside ACH files (#330)
- Update dependencies (#315, #324, #325, #326, #327, #328, #329)

## v0.12.11 (Released 2026-07-30)

BUILD

- Update `github.com/moov-io/ach` to v1.62.0
- Update `google.golang.org/grpc` to v1.82.1 (GO-2026-6061)
- Update dependencies (#309 to #322)

## v0.12.10 (Tagged 2026-07-30)

BUILD

- Update `github.com/moov-io/ach` to v1.62.0

## v0.12.9 (Released 2026-05-11)

BUILD

- Update dependencies (#257 to #305)

## v0.12.8 (Released 2025-07-14)

BUG FIXES

- filelist: fix concurrent collection

BUILD

- Update dependencies (#254, #255, #256)

## v0.12.7 (Released 2025-07-07)

IMPROVEMENTS

- filelist: read JSON paths as well (#250)
- filelist: make bucketLister.GetFiles concurrent, add telemetry (#253)

BUILD

- Update dependencies (#251, #252)

## v0.12.6 (Released 2025-06-24)

BUILD

- Update dependencies (#243, #245, #246, #248)

## v0.12.5 (Released 2025-05-19)

BUILD

- build: update moov-io deps

## v0.12.4 (Released 2025-03-21)

IMPROVEMENTS

- filelist: allow missing file headers/control records to be displayed
- webui: input#filename should always have a white background

## v0.12.3 (Released 2025-03-20)

BUILD

- build: cleanup makefile
- fix(deps): update module github.com/moov-io/ach to v1.45.1 (#239)
- refactor: convert project over to go:embed

## v0.12.2 (Released 2024-12-16)

IMPROVEMENTS

- webui: pass ?pattern to pagination links

## v0.12.1 (Released 2024-12-11)

IMPROVEMENTS

- webui: basic exact pattern filtering when listing files

BUILD

- chore(deps): update golang docker tag to v1.23
- fix(deps): update module cloud.google.com/go/storage to v1.48.0 (#234)
- fix(deps): update module github.com/moov-io/ach to v1.44.2 (#235)
- fix(deps): update module github.com/moov-io/base to v0.51.1
- fix(deps): update module github.com/moov-io/cryptfs to v0.7.3
- fix(deps): update module github.com/stretchr/testify to v1.10.0 (#231)

## v0.11.1 (Released 2024-04-08)

IMPROVEMENTS

- filelist: use buffered channel for consistent listings

BUILD

- fix(deps): update module golang.org/x/sync to v0.7.0

## v0.11.0 (Released 2024-04-05)

IMPROVEMENTS

- filelist: support optional path for ODFI files

BUILD

- build(deps): bump github.com/cloudflare/circl from 1.3.3 to 1.3.7
- build(deps): bump github.com/go-jose/go-jose/v3 from 3.0.0 to 3.0.3
- build(deps): bump golang.org/x/net from v0.22.0 to v0.24.0

## v0.10.8 (Released 2024-04-02)

IMPROVEMENTS

- filelist: only scan parts of bucket when listing files

BUILD

- chore(deps): update golang docker tag to v1.22
- fix(deps): update module cloud.google.com/go/storage to v1.40.0
- fix(deps): update module github.com/moov-io/ach to v1.37.2
- fix(deps): update module github.com/moov-io/base to v0.48.5
- fix(deps): update module github.com/stretchr/testify to v1.9.0
- fix(deps): update module gocloud.dev to v0.37.0

## v0.10.7 (Released 2023-08-31)

IMPROVEMENTS

- webui: offer the file creation time localized in the browser

BUILD

- build: update github.com/moov-io/base to v0.46.0
- feat: show file size on file display
- fix(deps): update module github.com/moov-io/ach to v1.32.2
- fix(deps): update module gocloud.dev to v0.34.0

## v0.10.6 (Released 2023-02-22)

BUILD

- chore(deps): update golang docker tag to v1.20
- fix(deps): update module github.com/moov-io/ach to v1.28.1
- fix(deps): update module github.com/moov-io/base to v0.39.0

## v0.10.5 (Released 2023-01-13)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.28.0
- fix(deps): update module github.com/moov-io/base to v0.38.0
- fix(deps): update module gocloud.dev to v0.28.0

## v0.10.4 (Released 2022-12-08)

BUILD

- build: update github.com/moov-io/ach to v1.26.1

## v0.10.3 (Released 2022-12-08)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.26.0
- fix(deps): update module github.com/moov-io/base to v0.37.0

## v0.10.2 (Released 2022-11-30)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.25.0

## v0.10.1 (Released 2022-11-18)

IMPROVEMENTS

- fix: decrypt initial bytes on iterative attempts

## v0.10.0 (Released 2022-11-18)

IMPROVEMENTS

- filelist: allow using multiple decryption keys

## v0.9.1 (Released 2022-11-15)

IMPROVEMENTS

ach-web-viewer supports the additional masking options provided by moov-io/ach v1.23.1

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.23.1
- fix(deps): update module github.com/moov-io/base to v0.36.2
- fix(deps): update module github.com/stretchr/testify to v1.8.1
- fix(deps): update module gocloud.dev to v0.27.0

## v0.8.4 (Released 2022-09-19)

BUILD

- build: require Go 1.19.1 in CI/CD

## v0.8.3 (Released 2022-09-19)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.20.0
- fix(deps): update module github.com/moov-io/base to v0.35.0
- fix(deps): update module gocloud.dev to v0.26.0

## v0.8.2 (Released 2022-05-18)

BUILD

- fix(deps): update github.com/protonmail/go-crypto digest to 902f79d
- fix(deps): update module github.com/moov-io/ach to v1.15.1
- fix(deps): update module github.com/moov-io/base to v0.29.2

## v0.8.1 (Released 2022-04-04)

BUILD

- fix(deps): update github.com/protonmail/go-crypto digest to 616f957
- fix(deps): update module github.com/moov-io/ach to v1.14.0
- fix(deps): update module gocloud.dev to v0.25.0

## v0.8.0 (Released 2022-03-21)

IMPROVEMENTS

- webui: display the file count for each date

BUILD

- build: update moov-io/base to v0.28.1
- chore(deps): update dependency golang to v1.18
- fix(deps): update github.com/protonmail/go-crypto commit hash to 70ae35b
- fix(deps): update module github.com/moov-io/ach to v1.13.1
- fix(deps): update module github.com/stretchr/testify to v1.7.1

## v0.7.0 (Released 2021-12-21)

ADDITIONS

- filelist: support "achgateway" as a source of files

BUILD

- fix(deps): update github.com/protonmail/go-crypto commit hash to a4f6767

## v0.6.0 (Released 2021-12-14)

IMPROVEMENTS

- web: include helpful links section
- web: include metadata section in response

BUG FIXES

- fix: nil checks found via linting, path traversal

BUILD

- fix(deps): update module github.com/moov-io/base to v0.27.1

## v0.5.0 (Released 2021-12-13)

IMPROVEMENTS

- filelist: support reading ListOpts from http endpoints
- web: print "Previous" and "Next" pagination links

## v0.4.0 (Released 2021-11-08)

BREAKING CHANGES

moov-io/base introduces errors when unexpected configuration attributes are found in the files parsed on startup.

BUILD

- docs: changelog updated for release v0.3.10
- fix(deps): update module github.com/moov-io/ach to v1.12.2
- fix(deps): update module github.com/moov-io/base to v0.27.0
- fix(deps): update module gocloud.dev to v0.24.0
- use ProtonMail crypto openpgp fork

## v0.3.10 (Released 2021-10-26)

IMPROVEMENTS

- gpg: use ProtonMail crypto openpgp fork in place of deprecated golang.org/x/crypto

## v0.3.9 (Released 2021-09-14)

IMPROVEMENTS

- webui: Better styling for long filepaths

## v0.3.8 (Released 2021-09-14)

IMPROVEMENTS

- filelist: show as much of partial files as possible

## v0.3.7 (Released 2021-09-14)

BUG FIXES

- web: guard for nil with ACH file validation

## v0.3.6 (Released 2021-09-13)

BUG FIXES

- filelist: skip missing directories

## v0.3.5 (Released 2021-08-18)

IMPROVEMENTS

- web: display a bit of the parent location for a file

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.11.0
- fix(deps): update module github.com/moov-io/base to v0.23.0

## v0.3.4 (Released 2021-07-26)

BUILD

- fix(deps): update module github.com/moov-io/ach to v1.10.1

## v0.3.3 (Released 2021-07-16)

IMPROVEMENTS

- docs: include full config and screenshots of new design

BUILD

- fix(deps): update golang.org/x/crypto commit hash to a769d52
- fix: Dockerfile to reduce vulnerabilities

## v0.3.2 (Released 2021-07-07)

IMPROVEMENTS

- web: fix ordering of date headers and display

## v0.3.1 (Released 2021-07-07)

IMPROVEMENTS

- web: improve display of date groups

## v0.3.0 (Released 2021-07-07)

IMPROVEMENTS

- web: improve style with fancy stylesheet
- web: pass through optional validation error when viewing file

## v0.2.1 (Released 2021-06-28)

This release contains MacOS and Windows binaries.

## v0.2.0 (Released 2021-06-28)

ADDITIONS

- web: include "Back" link when viewing a specific file

BUILD

- fix(deps): update golang.org/x/crypto commit hash to 5ff15b2
- fix(deps): update module github.com/moov-io/ach to v1.9.3

## v0.1.5 (Released 2021-06-09)

IMPROVEMENTS

- filelist: skip checking filepath stat info on service startup

## v0.1.4 (Released 2021-05-21)

IMPROVEMENTS

- service: setup HTTP server to run off sub-path
- web: include basePath in hyperlinks

## v0.1.0 (Released 2021-05-18)

Initial Release

- Basic website [listing all Source files](http://localhost:8585/)
   - Supporting filesystem reads and S3-compatiable (e.g. GCS) blob storage
