#!/usr/bin/env bash
# Build the Lambda binaries inside a golang Docker container and upload them
# to S3 in the layout the upstream Terraform module expects:
#   s3://${BUCKET}/buildkite-agent-scaler/v${VERSION}/handler.zip
#   s3://${BUCKET}/buildkite-agent-scaler/v${VERSION}/handler-arm64.zip
#
# Usage:
#   VERSION=1.0.0-teamtailor BUCKET=teamtailor-buildkite-artifacts ./scripts/upload-to-s3.sh
#
# Requires: docker, zip, aws (with credentials for the target bucket).
# No host Go toolchain or mise is needed — everything builds inside the container.

set -euo pipefail

: "${VERSION:?VERSION must be set, e.g. VERSION=1.0.0-teamtailor}"
: "${BUCKET:?BUCKET must be set, e.g. BUCKET=teamtailor-buildkite-artifacts}"

REGION="${REGION:-eu-west-1}"
GO_IMAGE="${GO_IMAGE:-golang:1.26}"
PREFIX="buildkite-agent-scaler/v${VERSION}"

cd "$(dirname "$0")/.."

build_for_arch() {
  local arch="$1"        # amd64 | arm64
  local out="$2"         # bootstrap | bootstrap-arm64

  echo "==> Building ${out} for linux/${arch} in ${GO_IMAGE}"
  docker run --rm \
    -v "$PWD:/src" -w /src \
    -e CGO_ENABLED=0 -e GOOS=linux -e "GOARCH=${arch}" \
    "$GO_IMAGE" \
    go build -ldflags="-s -w" -buildvcs=false -tags lambda.norpc \
      -o "$out" ./lambda
}

echo "==> Cleaning previous artifacts"
rm -f handler.zip handler-arm64.zip bootstrap bootstrap-arm64

build_for_arch amd64 bootstrap
build_for_arch arm64 bootstrap-arm64

echo "==> Packaging handler.zip"
zip -9 -j handler.zip bootstrap

echo "==> Packaging handler-arm64.zip"
# AWS Lambda expects the binary to be named `bootstrap` inside the zip.
cp bootstrap-arm64 bootstrap
zip -9 -j handler-arm64.zip bootstrap
rm -f bootstrap

echo "==> Uploading to s3://${BUCKET}/${PREFIX}/"
aws s3 cp --profile TT-CI --region "$REGION" handler.zip       "s3://${BUCKET}/${PREFIX}/handler.zip"
aws s3 cp --profile TT-CI --region "$REGION" handler-arm64.zip "s3://${BUCKET}/${PREFIX}/handler-arm64.zip"

echo
echo "Done. Reference from Terraform with:"
echo "  agent_scaler_s3_bucket_override         = \"${BUCKET}\""
echo "  buildkite_agent_scaler_version_override = \"${VERSION}\""
