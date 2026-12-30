<p align="center"><img src="assets/logo/sidera.svg" width="96" height="96" alt="sidera: a white four-pointed star with an S cut out of it, in a starry sky"></p>

# sidera-teams-plugin

Sends the notices of `sidera serve`, the server of [sidera](https://github.com/dihedron/sidera), to Microsoft Teams: when a voyage fails, waits for an answer or works again, a card with a link arrives in a channel or a chat.

The design is in [.specs/sidera-teams-plugin.md](.specs/sidera-teams-plugin.md), and in sidera's repository in [sidera-serve-notices.md](https://github.com/dihedron/sidera/blob/main/.specs/sidera-serve-notices.md).

## Status

Version 0.1.0, a preview, for trying the plugin out and commenting on it. Until 1.0.0, its settings may change between releases. It needs sidera 0.25.0 or later.

New in 0.1.0:

- **The kind of channel `teams`**, for a webhook of Workflows in Teams. The address is the one setting, and a secret.
- **A card for each notice**: what happened, who asked for the run and when, and a button that opens the page. No name in it can make a link or a mention.
- **The sidera-teams-plugin Manual**, attached to the release as a PDF: setup, operation and architecture and design.

Known limits:

- Tested against a server that answers as Microsoft documents it, not yet against Teams itself.
- Only webhooks that take any sender: the templates for people in an organization want a sign-in.
- Teams says that it took a message before it is in the channel. What fails after that shows only in the history of the workflow.
- No proxy: the workers have to reach Microsoft over HTTPS directly.

## Install

Check the release, then install the package on each worker of `sidera serve`; there are an `.rpm` and an `.apk` too:

```bash
repo=https://raw.githubusercontent.com/dihedron/sidera-teams-plugin/main
curl -fsSLO $repo/packaging/signing-key.asc
gpg --import signing-key.asc
gpg --verify checksums.txt.asc checksums.txt      # "Good signature from sidera-teams-plugin packaging"
sha256sum --check --ignore-missing checksums.txt
sudo apt install ./sidera-teams-plugin_0.1.0_linux_amd64.deb
sha256sum /usr/lib/sidera/plugins/teams/0.1.0/linux_amd64/sidera-teams    # for the configuration
```

## Use

In Teams, open the *Workflows* app and make a workflow from the template *Send webhook alerts to a channel*. Put the address that it shows into a file that only the worker reads, and name the plugin and the channel in the configuration of the workers:

```yaml
channels:
  - name: ops-teams
    kind: teams
    plugin: teams 0.1.0
    settings:
      url: file:/etc/sidera/worker/teams
plugins:
  - {name: teams, version: 0.1.0, sha256: 5f2c...}
```

Restart the workers, and make a rule for `ops-teams` on the page of a voyage or a project. The button *Send a test* tries it.

The manual says more: errors, limits, the threat model.

## Build

```bash
make          # lint, then build for the current platform into dist/
make test     # tests with coverage and the race detector
make help     # every target
```

Building needs Go (the version in `go.mod`), [GoReleaser](https://goreleaser.com) v2 and golangci-lint v2.14.

[RELEASING.md](RELEASING.md) says how a release is made.

## License

AGPL-3.0-only; see [LICENSE](LICENSE). sidera is under the same license, and runs the plugin as a separate program.
