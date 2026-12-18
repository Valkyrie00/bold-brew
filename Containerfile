FROM golang:1.26.12

# Tool versions
ARG GOLANGCI_LINT_VERSION=v2.11.4
ARG GORELEASER_VERSION=v2.20.6
ARG GOVULNCHECK_VERSION=v1.11.0
ARG GOSEC_VERSION=v2.30.0

# Install dependencies
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(go env GOPATH)/bin ${GOLANGCI_LINT_VERSION}
# GoReleaser >= v2.18 (needed for release.preflight in .goreleaser.yaml) requires Go 1.27 to build,
# so let the go command fetch the required toolchain for this install only.
RUN GOTOOLCHAIN=auto go install github.com/goreleaser/goreleaser/v2@${GORELEASER_VERSION}

# Install security tools
RUN go install golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION}
RUN go install github.com/securego/gosec/v2/cmd/gosec@${GOSEC_VERSION}

WORKDIR /app
