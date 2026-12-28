# system-update-notifier

[![Go Release Builder](https://github.com/qaldak/system-update-notifier/actions/workflows/go-release-builder.yml/badge.svg)](https://github.com/qaldak/system-update-notifier/actions/workflows/go-release-builder.yml)

[![Go Builder](https://github.com/qaldak/system-update-notifier/actions/workflows/go-builder.yml/badge.svg?branch=main)](https://github.com/qaldak/system-update-notifier/actions/workflows/go-builder.yml)

## Description

Notify to Slack channel if system upgrades on Debian-based Linux are available.<br>
On DietPi: <br>

- for Dietpi upgrades, check /run/dietpi/.updates_available<br>
- for apt upgrades, check /run/dietpi/.apt_updates<br>

On Debian-based Linux checking updates by Apt package manager.<br>
<br>

## Getting started

### Debian stable release notifications

On Debian, install the local release lookup tool once:

```sh
sudo apt install distro-info
```

Keep `distro-info-data` up to date. The notifier compares
`debian-distro-info --stable --release` with `VERSION_ID` in `/etc/os-release`.
A newer stable major release triggers a notification even if APT reports no
package updates. Equal or older releases do not trigger a release notification.
If the tool is missing, the regular package check still runs. DietPi uses
its own update check.

The release check uses `ID=debian` and a positive integer `VERSION_ID`.
Derivatives reporting these values, such as Proxmox VE or some Raspberry Pi OS
installations, may receive a Debian stable notification before their own upgrade
path is available. Check the distribution's upgrade instructions before upgrading.

### Download binary

Sysup-notifier binaries are available for **amd64, armv7 or arm64**. Ready to download from release. <br>
#### **amd64**

```
wget -c https://github.com/qaldak/system-update-notifier/releases/download/1.1.1/system-update-notifier_1.1.1_linux_amd64.tar.gz
```

#### **arm64**
```
wget -c https://github.com/qaldak/system-update-notifier/releases/download/1.1.1/system-update-notifier_1.1.1_linux_arm64.tar.gz
```

#### **armv7**
```
wget -c https://github.com/qaldak/system-update-notifier/releases/download/1.1.1/system-update-notifier_1.1.1_linux_armv7.tar.gz
```

### Configuration

#### **.env File**

Following variables has to be defined in `.env` file for Slack notifications:<br>

```
SLACK_AUTH_TOKEN={Foo}
SLACK_CHANNEL_ID={Bar}
```

The `.env` file must be **located in the working directory**.
<br>

### Execute

#### **Command line**

`go run cmd/sysup-notifier/sysup-notifier.go [--log /path/to/logfile.log] [--debug]`<br>

or as binary executable: <br>

`./sysup-notifier [--log /path/to/logfile.log] [--debug]`

optional parameter:

- "--log" creates logfile
- "--debug" set loglevel to DEBUG

#### **Cronjob**

`05 0 * * * cd <CWD> ; go run cmd/sysup-notifier/sysup-notifier.go [--log /path/to/logfile.log] [--debug]` <br>

or as binary executable: <br>

`05 0 * * * cd <CWD> ; ./sysup-notifier [--log /path/to/logfile.log] [--debug]`

Use Cronjob of root. For checking apt package manager `sudo` is needed/used.<br>

#### **Logfile**

By default, Logfile is created in the subdirectory `log/` of the working directory.<br>
Logrotation is not supported. Use an external program like `logrotate`.<br>
<br>
In case you don't want create a logfile, you can set the option `--log none`. Then no logfile will be created, but `Stdout` is used.

<br>

### Requirements

#### **Debian release notifications**

Install `distro-info` for the `debian-distro-info` command and keep
`distro-info-data` current. APT package notifications work without this tool.

#### **Go installation**

For use, Go must be installed on the systems. Otherwise you have to build this code for your platform and run as a binary executable.

#### **Root permissions**

For checking apt package manager sudo permissions are needed. For this case, you have to use an user with sudo permissions. According your permission settings, you have to enter password for running the program..<br>
For Cronjob: test first user settings or run the job under root user.
<br>
<br>

## Contribute

Contributions are welcome!<br>
<br>

### Branches and commits

Branch names get a descriptive prefix: `feature/`, `fix/`, `build/`, `chore/`, `docs/`, `tests/`, ...

Releases are created **automatically** when a PR is merged into `main`
([release workflow](.github/workflows/release.yml), [semantic-release](https://semantic-release.gitbook.io/)).
The next version is derived from the [Conventional Commits](https://www.conventionalcommits.org/) message,
which is the **PR title** when using *Squash and merge*:

| Message | Release |
|---|---|
| `fix: ...`, `perf: ...` | patch (1.2.26 → 1.2.27) |
| `feat: ...` | minor (1.2.26 → 1.3.0) |
| `feat!: ...` or footer `BREAKING CHANGE: ...` | major (1.2.26 → 2.0.0) |
| `build(deps): ...`, or any type with scope `security`, e.g. `chore(security): ...` | patch |
| other `build:`, `chore:`, `ci:`, `docs:`, `test:`, `refactor:`, `style:` | no release |

Security fixes should use `fix(security): ...`; the `security` scope guarantees a release whatever the type.

After a release is created, GoReleaser builds the binaries and attaches them to it.

The Go toolchain is pinned in `go.mod` (`toolchain` line) and used by all workflows. Every Monday a workflow
([go-toolchain-update](.github/workflows/go-toolchain-update.yml)) opens a PR `build(deps): bump Go toolchain to ...`
if a newer Go version exists. Merging it creates a patch release, so Go standard library security fixes reach the binaries.

## Licence

Unless otherwise specified, all code is released under the [MIT License (MIT)](LICENSE).<br>
For used or linked components the respective license terms apply.
