# Kaniko cache cleaner

Removes old Kaniko cache versions from one Forgejo organization. The Flux
tenant CronJob runs this image weekly using that tenant's registry credentials.

`REGISTRY_BACKEND` selects the registry backend. It defaults to `forgejo`,
which is currently the only supported value. Unsupported values fail explicitly.
New backends implement the [cleaner interface](internal/cleaner/cleaner.go)
and use the [shared cache policy](internal/cleaner/policy.go) before being
registered in the factory package. Each backend must validate its own metadata
and apply registry-specific deletion safeguards.

Set `FORGEJO_URL` to the Forgejo HTTP(S) origin, `FORGEJO_OWNER` to the
organization, and `FORGEJO_USERNAME` and `FORGEJO_PASSWORD` to credentials
with package access. Errors are reported and cause a nonzero exit.

Only container packages ending in `/kaniko-cache` with 64-character lowercase
hexadecimal versions older than 30 days are deleted. This naming pattern is
reserved for disposable cache layers. Forgejo garbage collection is still
needed to reclaim unreferenced blobs.

```sh
make          # Check and build bin/kaniko-cache-cleaner
make check    # Check formatting, vet, and test
make fmt      # Format Go files
make clean    # Remove the built binary
docker buildx build -t kaniko-cache-cleaner:"$(cat VERSION)" .
```

`make run` executes the cleaner using the configured registry credentials and
deletes eligible cache versions.

GitHub Actions checks formatting, tests, and the image build. Release Please
uses conventional commits to propose releases, update `VERSION`, and maintain
`CHANGELOG.md`. It does not publish the image; publish the release image and
update the tenant CronJob tag separately. GitHub's default token does not
trigger CI for Release Please pull requests; use an appropriately scoped token
if those pull requests must run CI automatically.
