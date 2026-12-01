ROOT           := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
SERVER_VERSION ?= $(shell git -C $(ROOT) describe --tags --always --dirty 2>/dev/null || echo dev)
GO_VERSION     := $(shell awk '/^go /{print $$2}' ${ROOT}/go.mod)
DATETIME       := $(shell date -u +%Y-%m-%dT%T.%2NZ)
REGISTRY       := quay.io
ORG            := appzygy
CHART_VERSION  := $(shell grep '^version:' ${ROOT}/charts/ociregistry/Chart.yaml | awk '{print $$2}')
DIST           := $(ROOT)/dist
RELEASE_ARCHES ?= amd64 arm64

.PHONY : all
all: help

.PHONY: vartest
vartest:
	@echo SERVER_VERSION=$(SERVER_VERSION)
	@echo GO_VERSION=$(GO_VERSION)
	@echo CHART_VERSION=$(CHART_VERSION)

.PHONY: go-install
go-install:
	go install github.com/norwoodj/helm-docs/cmd/helm-docs@latest
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
	go install github.com/vladopajic/go-test-coverage/v2@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest

.PHONY: oapi-codegen # requires go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
oapi-codegen:
	oapi-codegen -config $(ROOT)/api/server.cfg.yaml $(ROOT)/api/ociregistry.yaml
	oapi-codegen -config $(ROOT)/api/models.cfg.yaml $(ROOT)/api/ociregistry.yaml

.PHONY: test
test:
	go test $(ROOT)/cmd/... $(ROOT)/impl/... $(ROOT)/mock/...\
	  -coverpkg ./... -covermode=atomic\
	  -v -cover -coverprofile=$(ROOT)/cover.out

.PHONY: coverage
coverage:
	go tool cover -html=$(ROOT)/cover.out

.PHONY: update-modules
update-modules:
	go get -u ./...
	rm go.sum
	sed -i '/\/\/ indirect/d' go.mod
	go mod tidy
	go build ./...
	$(MAKE) test

.PHONY: coverage-rpt
coverage-rpt: # requires go install github.com/vladopajic/go-test-coverage/v2@latest
	go-test-coverage --config=$(ROOT)/.testcoverage.yml

.PHONY: vet
vet:
	go vet $(ROOT)/cmd $(ROOT)/impl/... $(ROOT)/mock

.PHONY: vulncheck # requires go install golang.org/x/vuln/cmd/govulncheck@latest
vulncheck:
	govulncheck -show verbose $(ROOT)/cmd/... $(ROOT)/impl/...

.PHONY: gocyclo
gocyclo:
	gocyclo -over 15 -ignore "merge.go|_test|ociregistry.go" $(ROOT)/cmd $(ROOT)/impl/

.PHONY: server
server:
	CGO_ENABLED=0 go build -ldflags "-X 'main.buildVer=$(SERVER_VERSION)' -X 'main.buildDtm=$(DATETIME)'"\
	 -a -o $(ROOT)/bin/ociregistry $(ROOT)/cmd/*.go

.PHONY: server-install
server-install:
	$(ROOT)/systemd-service/manual-install

.PHONY: staticcheck
staticcheck:
	docker run --rm\
	  -v $(ROOT):/src:ro\
	  -v staticcheck-cache:/cache\
	  -e GOPATH=/cache/gopath\
	  -e GOMODCACHE=/cache/mod\
	  -e GOCACHE=/cache/build\
	  -e XDG_CACHE_HOME=/cache/xdg\
	  -w /src\
	  golang:$(GO_VERSION)\
	  sh -c 'go install honnef.co/go/tools/cmd/staticcheck@latest && $$GOPATH/bin/staticcheck ./...'

.PHONY: image
image:
	docker buildx inspect ociregistry > /dev/null 2>&1 && docker buildx rm ociregistry || :
	docker buildx create --name ociregistry --driver docker-container
	docker buildx build --platform linux/arm64,linux/amd64\
	 --builder=ociregistry\
	 --push --provenance=false --sbom=false\
	 --tag $(REGISTRY)/$(ORG)/ociregistry:$(SERVER_VERSION)\
	 --build-arg SERVER_VERSION=$(SERVER_VERSION)\
	 --build-arg DATETIME=$(DATETIME)\
	 --build-arg GO_VERSION=$(GO_VERSION)\
	 $(ROOT)

.PHONY: old-image # save this for desktop testing
old-image:
	docker buildx build --tag $(REGISTRY)/$(ORG)/ociregistry:$(SERVER_VERSION)\
	 --build-arg SERVER_VERSION=$(SERVER_VERSION)\
	 --build-arg DATETIME=$(DATETIME)\
	 --build-arg GO_VERSION=$(GO_VERSION)\
	 $(ROOT)

.PHONY: image-archive # run after 'make image' so the buildx builder cache is warm
image-archive:
	mkdir -p $(DIST)
	docker buildx build --platform linux/arm64,linux/amd64\
	 --builder=ociregistry\
	 --provenance=false --sbom=false\
	 --output type=oci,dest=$(DIST)/ociregistry-image_$(SERVER_VERSION).oci.tar\
	 --tag $(REGISTRY)/$(ORG)/ociregistry:$(SERVER_VERSION)\
	 --build-arg SERVER_VERSION=$(SERVER_VERSION)\
	 --build-arg DATETIME=$(DATETIME)\
	 --build-arg GO_VERSION=$(GO_VERSION)\
	 $(ROOT)

.PHONY: release-binaries
release-binaries:
	rm -rf $(DIST)/binaries && mkdir -p $(DIST)/binaries
	set -e; for arch in $(RELEASE_ARCHES); do\
	  name=ociregistry_$(SERVER_VERSION)_linux_$$arch;\
	  stage=$(DIST)/binaries/$$name;\
	  mkdir -p $$stage/bin;\
	  GOOS=linux GOARCH=$$arch CGO_ENABLED=0 go build -trimpath\
	   -ldflags "-s -w -X 'main.buildVer=$(SERVER_VERSION)' -X 'main.buildDtm=$(DATETIME)'"\
	   -o $$stage/bin/ociregistry $(ROOT)/cmd;\
	  cp -r $(ROOT)/systemd-service $(ROOT)/LICENSE $(ROOT)/README.md $$stage/;\
	  tar -czf $(DIST)/$$name.tar.gz -C $(DIST)/binaries $$name;\
	done
	rm -rf $(DIST)/binaries

.PHONY: release-notes
release-notes:
	@$(ROOT)/scripts/release-notes $(SERVER_VERSION)

.PHONY: helm-docs # requires https://github.com/norwoodj/helm-docs
helm-docs:
	helm-docs --chart-search-root $(ROOT)/charts

.PHONY: helm-package
helm-package:
	helm package $(ROOT)/charts/ociregistry

.PHONY: helm-push
helm-push:
	helm push $(ROOT)/ociregistry-$(CHART_VERSION).tgz oci://quay.io/appzygy/helm-charts

.PHONY: helm-artifacthub # requires https://oras.land/docs/installation/#linux
helm-artifacthub:
	oras push\
	 quay.io/appzygy/helm-charts/ociregistry:artifacthub.io\
	 --config /dev/null:application/vnd.cncf.artifacthub.config.v1+yaml\
	 $(ROOT)/charts/artifacthub-repo.yml:application/vnd.cncf.artifacthub.repository-metadata.layer.v1.yaml

.PHONY: update-go
update-go:
	@$(ROOT)/scripts/update-golang

.PHONY: bump-go
bump-go:
	@test -n "$(GO_VERSION_NEW)" || (echo "GO_VERSION_NEW required, e.g. make bump-go GO_VERSION_NEW=1.27.4"; exit 1)
	sed -i "s/^go .*/go $(GO_VERSION_NEW)/" $(ROOT)/go.mod
	go build ./...
	$(MAKE) test

.PHONY: bump-chart
bump-chart:
	@test -n "$(CHART_VERSION_NEW)" || (echo "CHART_VERSION_NEW required, e.g. make bump-chart CHART_VERSION_NEW=1.20.0"; exit 1)
	sed -i "s/^version:.*/version: $(CHART_VERSION_NEW)/" $(ROOT)/charts/ociregistry/Chart.yaml
	sed -i "s/^appVersion:.*/appVersion: $(CHART_VERSION_NEW)/" $(ROOT)/charts/ociregistry/Chart.yaml

.PHONY : help
help:
	@echo "$$HELPTEXT"

export HELPTEXT
define HELPTEXT
make: Available targets for this project:
* bump-chart:             Set version and appVersion in Chart.yaml. E.g.: make bump-chart CHART_VERSION_NEW=1.20.0
* bump-go:                Set the go version in go.mod, then build and test. E.g.: make bump-go GO_VERSION_NEW=1.27.2
* coverage:               Show coverage of the most recent test run in a browser (does not run tests)
* coverage-rpt:           Create a coverage report of most recent test run (requires github.com/vladopajic/go-test-coverage/v2)
* go-install:             Run go install for components needed locally by the targets
* gocyclo:                Run gocyclo
* helm-artifacthub:       Push Artifact hub verified-publisher file to Quay (requires https://oras.land/docs/installation/#linux)
* helm-docs:              Build the Helm chart README (requires github.com/norwoodj/helm-docs/cmd/helm-docs)
* helm-package:           Build the Helm chart tarball
* helm-push:              Publish the Helm chart to Quay
* image:                  Build the multi-arch server image and push it to the registry
* image-archive:          Build the multi-arch server image as an OCI archive in dist/ (no push). Run after 'image'
* oapi-codegen:           Scaffolds the REST API in api/ from ociregistry.yaml (requires github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen)
* old-image:              Single-arch local image build (for desktop testing)
* release-binaries:       Build and tarball linux binaries for each of RELEASE_ARCHES into dist/
* release-notes:          Print GitHub release notes for SERVER_VERSION (CHANGELOG section + commits since last tag)
* server:                 Build the server binary into bin/ociregistry
* server-install:         Run systemd-service/manual-install to install the server as a systemd service (requires sudo)
* staticcheck:            Run staticcheck in a docker container against the code on the file system
* test:                   Run the unit tests
* update-go:              Download and install the latest Go (requires sudo)
* update-modules:         go get -u + go mod tidy, then a validation build and test
* vartest:                Print the computed version variables
* vet:                    Run go vet
* vulncheck:              Run govulncheck (requires golang.org/x/vuln/cmd/govulncheck)
endef
