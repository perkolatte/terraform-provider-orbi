# Releasing to the Terraform Registry

One-time setup, then a tag per release. Nothing here is automated by the repo —
these are the manual steps you run.

## One-time setup

1. **Create a GPG signing key** (if you don't have one):
   ```sh
   gpg --full-generate-key          # RSA 4096, no expiry is fine
   gpg --list-secret-keys --keyid-format=long
   ```
2. **Add the PUBLIC key to the Terraform Registry** account
   (registry.terraform.io → User Settings → Signing Keys):
   ```sh
   gpg --armor --export <KEY_ID>
   ```
3. **Add two GitHub repo secrets** (Settings → Secrets and variables → Actions):
   - `GPG_PRIVATE_KEY` — `gpg --armor --export-secret-keys <KEY_ID>`
   - `PASSPHRASE` — the key's passphrase
4. **Connect the repo on the Registry** (Publish → Provider) once it's public.

> Keep the private key and passphrase out of the repo. Only the GitHub secrets
> and your local keychain should hold them.

## Each release

1. Update `CHANGELOG.md` (move items out of _Unreleased_).
2. Make sure `make docs` output is committed and `make test` passes.
3. Tag and push:
   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```
4. The `release` workflow runs GoReleaser: it builds the cross-platform
   binaries, signs the checksums with your key, and creates the GitHub release.
   The Registry picks up the new version automatically.

## Sanity-check the config locally (optional)

```sh
goreleaser check                     # validate .goreleaser.yml
goreleaser release --snapshot --clean --skip=sign   # dry-run build, no publish
```
