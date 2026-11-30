# Tests and releases

From the repository root, run `mise trust`, `mise install`, then `mise run test`.
This uses the same Go toolchain and test command as GitHub Actions. On Linux
with Docker, `mise run test:images` also builds both commands and checks their
version and revision inside the Alpine and Ubuntu images.

Pushes and pull requests run both checks. After they pass, a `vMAJOR.MINOR.PATCH`
or `snapshot-NAME` tag publishes binaries for Linux and Windows (amd64/386)
and macOS (amd64/arm64) as GitHub Release assets. Configure `DOCKER_USERNAME`
and `DOCKER_PASSWORD` (a Docker Hub write token) as Actions secrets for
`echocat/goxr`. As in the previous pipeline, snapshot releases also update
the `latest`, `alpine` and `ubuntu` Docker tags.
