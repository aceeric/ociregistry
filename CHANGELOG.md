# CHANGELOG

## 2.4.0

13-Dec-2026

1. Go 1.27.5
2. Module updates: aws/aws-sdk-go-v2/config v1.33.30, aws/aws-sdk-go-v2/service/ecr v1.71.1, getkin/kin-openapi v0.154.0, oapi-codegen/runtime v1.10.0, urfave/cli/v3 v3.15.2
3. Introduce [Task](https://taskfile.dev/) (Tasks same as Make targets.)

## 2.3.0

27-Nov-2026

Please see the [Release Notes](release_notes/2.3.0.md) for additional details.

1. Implement the watcher: watch the preload directory for new/changed image list files and tarballs and load while server is running
2. Module updates: aws/aws-sdk-go-v2/config v1.33.22, aws/aws-sdk-go-v2/service/ecr v1.69.1, oapi-codegen/runtime v1.9.1
3. Update workflow versions
4. Add `staticcheck` Makefile target
5. Misc. source documentation cleanups
6. Change console logging to show UTC timstamps vs time since start

## 2.2.0

14-Nov-2026

Please see the [Release Notes](release_notes/2.2.0.md) for additional details.

1. Replace [echo](https://github.com/labstack/echo) server with golang [net/http](https://pkg.go.dev/net/http) package since most REST API scaffolding was already provided by [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)
2. Store manifest dates as UTC ("Z" suffix) and auto-convert on first start of **this** version (or later) running over a prior version's file system
3. Optimize manifest _pull date_ update for better concurrency
4. Improve load test driver to load the server more aggressively
5. Add `/cmd/config` endpoint to view running server config (with secrets masked)
6. Fix REST API response buffering defect
7. Add release link to Mkdocs
8. Update README with releases
9. Correct outdated Helm chart README verbiage
10. Add a `--count` arg to the `prune` CLI subcommand defaulting to `5` as a safety
11. Module updates: aceeric/imgpull v1.17.0, aws/aws-sdk-go-v2/config v1.33.18, aws/aws-sdk-go-v2/service/ecr v1.67.6, getkin/kin-openapi v0.153.0, oapi-codegen/nethttp-middleware v1.3.1, oapi-codegen/runtime v1.9.0, yaml/v4 v4.0.0
12. Go 1.27.4


## 2.1.0

09-Nov-2026

1. Add GitHub releases

## 2.0.0

01-Nov-2026

1. Release tag for items listed in `2.0.0-prerelease` below. Please see the [Release Notes](release_notes/2.0.0.md).
2. Module updates: aceeric/imgpull v1.16.0

## 2.0.0-prerelease

26-Oct-2026

> TODO - Update documentation after testing

1. Refactor in-memory and on-disk caching design. Server will automatically migrate cache on startup or can be done manually via `ociregistry migrate-cache`
2. Identify and fix concurrency issues on startup, shutdown, prune, including blob pull reliability
2. Support mutable tags via new `--no-cache` arg(s) (#35)
3. Via `imgpull` library, handle token expiry during blob pulls over slow link / large blobs
4. Preserve image url tag case (previous version lowercased which is technically not correct)
5. Go 1.27.3
6. Module updates: aceeric/imgpull v1.15.2-0.20261026220424-c456a2229377 (until that module tested more), aws/aws-sdk-go-v2/config v1.33.11, aws/aws-sdk-go-v2/service/ecr v1.67.0, getkin/kin-openapi v0.152.0, labstack/echo/v4 v4.16.2, oapi-codegen/echo-middleware v1.2.1, oapi-codegen/runtime v1.8.0, prometheus/client_golang v1.25.0, urfave/cli/v3 v3.14.0

## 1.20.0

11-Sep-2026

1. Manually bump `golang.org/x/crypto` to latest since `labstack/echo/v4` has not yet done so. (Artifacthub complains.)

## 1.19.0

06-Sep-2026

1. Go from 1.27.0 to 1.27.1
2. Module updates: aws/aws-sdk-go-v2/config v1.33.3, aws/aws-sdk-go-v2/service/ecr v1.64.0

## 1.18.0

28-Aug-2026

1. Go from 1.26.6 to 1.27.0
2. Module updates: aceeric/imgpull v1.15.1, aws/aws-sdk-go-v2/config v1.33.1, aws/aws-sdk-go-v2/service/ecr v1.62.1, getkin/kin-openapi v0.149.0, oapi-codegen/runtime v1.7.0, opencontainers/go-digest v1.0.0, sirupsen/logrus v1.10.2, urfave/cli/v3 v3.11.0

## 1.17.0

11-Aug-2026

1. Go from 1.26.5 to 1.26.6
2. Module updates: aws/aws-sdk-go-v2/config v1.32.37, aws/aws-sdk-go-v2/service/ecr v1.60.6, getkin/kin-openapi v0.146.0, oapi-codegen/echo-middleware v1.1.0, oapi-codegen/runtime v1.6.0, prometheus/client_golang v1.24.1, sirupsen/logrus v1.10.0

## 1.16.0

11-Aug-2026

1. Support the ability to load from image tarballs (e.g. `docker save`, `ctr export`, etc.)

## 1.15.0

12-Jul-2026

1. Go from 1.26.4 to 1.26.5
2. Module updates: aws/aws-sdk-go-v2/config v1.32.29, getkin/kin-openapi v0.142.0

## 1.14.0

07-Jul-2026

1. Go from 1.26.3 to 1.26.4
2. Module updates: aceeric/imgpull v1.14.0, aws-sdk-go-v2/config v1.32.28, aws/aws-sdk-go-v2/service/ecr v1.59.0, getkin/kin-openapi v0.140.0, labstack/echo/v4 v4.15.4, oapi-codegen/runtime v1.4.2, urfave/cli/v3 v3.10.1, yaml/v4 v4.0.0-rc.6

## 1.13.0

16-May-2026

1. Go from 1.26.2 to 1.26.3
2. Module updates: aws-sdk-go-v2/config v1.32.17, aws-sdk-go-v2/service/ecr v1.57.2, getkin/kin-openapi v0.138.0, labstack/echo/v4 v4.15.2, urfave/cli/v3 v3.9.0

## 1.12.7

20-Apr-2026

1. Go from 1.26.1 to 1.26.2
2. Module updates: aws-sdk-go-v2/config v1.32.16, aws/aws-sdk-go-v2/service/ecr v1.57.1, getkin/kin-openapi v0.135.0, oapi-codegen/runtime v1.4.0, urfave/cli/v3 v3.8.0

## 1.12.6

07-Mar-2026

1. Go from 1.26.0 to 1.26.1
2. aws-sdk-go-v2/config v1.32.11, aws-sdk-go-v2/service/ecr v1.55.4

## 1.12.5

02-Mar-2026

1. Module updates: aws-sdk-go-v2/config v1.32.10, aws-sdk-go-v2/service/ecr v1.55.3, labstack/echo/v4 v4.15.1, oapi-codegen/runtime v1.2.0, urfave/cli/v3 v3.7.0

## 1.12.4

20-Feb-2026

1. Go from 1.25.7 to 1.26.0
2. Helm docs fix
3. Implement changes from 1.26.0 'go fix'
4. Module updates: aws-sdk-go-v2/config v1.32.9, aws-sdk-go-v2/service/ecr v1.55.2

## 1.12.3

16-Feb-2026

1. Support `HTTPRoute` resource.

## 1.12.2

06-Feb-2026

1. Properly shut down the HTTP server with a timeout to allow connections to go idle. Supports the Ociregistry pod being evicted to a new Node, or rollout restarted.
2. Go from 1.25.6 to 1.25.7

## 1.12.1

04-Feb-2026

1. Handle SIGTERM (to gracefully stop the server)
2. Support rolling update
3. Specify termination grace period for the Ociregistry pod
4. Add volume and pod sizing documentation
5. Do not attempt MkdirAll on each blob write - expect filesystem initialized correctly at startup
6. Move health check start until after server is running

## 1.12.0

02-Feb-2026

1. Go from 1.25.5 to 1.25.6
2. Enhance pullthru test script, supports load test in cluster
3. Module updates: aws-sdk-go-v2/config v1.32.7, aws-sdk-go-v2/service/ecr v1.55.1, labstack/echo/v4 v4.15.0, logrus v1.9.4, urfave/cli/v3 v3.6.2, yaml/v4 v4.0.0-rc.4
4. Add Helm test values files
5. Testing updates
6. Add missing file close in blob download
7. Update Helm chart to support metrics exposition
8. Minor doc cleanups

## 1.11.1

21-Dec-2025

1. Fix load/preload by digest (#27)

## 1.11.0

20-Dec-2025

1. Implement Amazon ECR token-based auth (#26).

## 1.10.0

18-Dec-2025

1. Handle up to three levels of repository segments including in-path namespace (total 4 path components). Example: `docker pull ociregistry:8080/registry.gitlab.com/gitlab-org/gitlab-runner/gitlab-runner-helper:x86_64-v18.5.0` (#24).

## 1.9.9

06-Dec-2025

1. Go from 1.25.4 to 1.25.5

## 1.9.8

05-Dec-2025

1. Support a default namespace, e.g. `pull localhost:8080/hello-world:latest` from Dockerhub.
2. Clone the default transport to avoid leaking goroutines (#22).
3. Implement observability using Prometheus/Grafana.
4. Implement and document a load test (#23).

## 1.9.7

11-Nov-2025

1. Do not set blob content length header if the client sends the `Range` header in the http request. Fixes problem when containerd is configured for chunking. Delegates chunking to the go `http` package
1. Go from 1.25.1 to 1.25.4
1. Remove un-needed `coverage` target in workflow
1. Support registry password as env var (#21)
1. When logging is set to `--log-level=debug`, log HTTP request headers
1. Support a default namespace (e.g. `--default-ns=docker.io`) allowing `docker pull ociregistry:8080/hello-world` to pull from `docker.io` (for example)
1. Misc. documentation improvements

## 1.9.6

06-Oct-2025

1. Fix bug in bearer auth.

## 1.9.5

27-Sep-2025

1. Module Updates: `aceeric/imgpull=v1.12.2`, `getkin/kin-openapi=v0.133.0`, `labstack/echo/v4=v4.13.4`, `oapi-codegen/runtime=v1.1.2`, `urfave/cli/v3=v3.4.1`
1. Switch from `gopkg.in/yaml.v3` to `go.yaml.in/yaml/v4`
1. Don't check for writable cache dir when running `ociregistry list` command
1. Go from `1.25.0` to `1.25.1`
1. Improve help
1. Support -1 count for "all" on `cmd` REST methods (e.g. `curl "http://localhost:8080/cmd/manifest/list?count=-1"`)
1. Add documentation using Mkdocs hosted on GitHub pages - https://aceeric.github.io/ociregistry
1. Add this change log

## 1.9.4

08-Sep-2025

1. Go formatting
1. Fix typo in source code docs
1. Helm chart support fot priorityClassName (#16)
