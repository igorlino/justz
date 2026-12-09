# Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

The release workflow sends `justz.exe` in the Windows archives to SignPath for signing once SignPath Foundation approves the project.
Until then, the Windows binaries are not signed, and Windows Smart App Control blocks them: see the [FAQ](faq.md#windows-blocks-justzexe).

## What is signed

| Release asset | Signed file |
| --- | --- |
| `justz-<version>-windows-amd64.zip` | `justz.exe` |
| `justz-<version>-windows-arm64.zip` | `justz.exe` |

The Linux and macOS archives are not code-signed.
Every archive has a SHA256 checksum and a build provenance attestation: see [Verify a download](installation.md#verify-a-download).

## How a release is signed

1. A version tag starts the [release workflow](../.github/workflows/release.yml) on a GitHub-hosted runner.
2. The workflow builds every archive from the tagged source, then uploads the Windows archives to SignPath as a workflow artifact.
3. SignPath checks that the artifact comes from this repository's workflow, and an approver approves the request by hand.
4. SignPath signs `justz.exe` in each archive, with the product name `justz` and the version of the tag.
   [`packaging/windows/signpath-artifact-configuration.xml`](../packaging/windows/signpath-artifact-configuration.xml) states what is signed.
5. The workflow replaces the Windows archives and their checksums in the draft release, attests every archive, and publishes the release.

Only builds of this repository's own source are signed.
`justz` has no third-party binaries to include.

## Team roles

| Role | Members |
| --- | --- |
| Committers and reviewers | [Igor Lino](https://github.com/igorlino), the [owner](https://github.com/igorlino/justz) of the repository |
| Approvers | [Igor Lino](https://github.com/igorlino) |

Changes from anyone else are reviewed by the owner before they are merged: see [CONTRIBUTING.md](../CONTRIBUTING.md).
Every team member uses multi-factor authentication for GitHub and for SignPath.

## Privacy policy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

`justz` makes no network connections of its own.
It runs `just` and the commands of a project's justfile when the user asks for them.

## Check a signature

In PowerShell:

```powershell
Get-AuthenticodeSignature .\justz.exe | Format-List Status, SignerCertificate
```

A signed binary shows `Status: Valid` and a certificate issued to SignPath Foundation.

## Report a problem

A signed binary that misbehaves, or a signature you did not expect: report it as a security problem, as [SECURITY.md](../SECURITY.md) says.
