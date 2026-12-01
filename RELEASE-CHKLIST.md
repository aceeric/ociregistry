# Release Steps

Identical for `task` and `make` (`task` is shown):

| Step                                                     | Command                                    |
|----------------------------------------------------------|--------------------------------------------|
| Download and install latest go version                   | `sudo task update-go`                      |
| Update go version in go.mod if a new version available   | `task bump-go GO_VERSION_NEW=n.nn.n`       |
| Update dependencies in go.mod                            | `task update-modules`                      |
| Bump chart version                                       | `task bump-chart CHART_VERSION_NEW=n.nn.n` |
| Update CHANGELOG.md (add a `## n.nn.n` section)          | manual                                     |
| (Optional) Preview the GitHub release notes              | `task release-notes SERVER_VERSION=ref`    |
| Commit to main                                           | manual                                     |
| Tag n.nn.n (use n.nn.n-xxx for a pre-release)            | manual                                     |
| Push main branch and tag                                 | manual                                     |
| `.github/workflows/release.yml` runs automatically       | github workflow                            |
| Locally, build the server and update the systemd service | `task server && sudo task server-install`  |
