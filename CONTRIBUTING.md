# Contributing

`justz` welcomes contributions: bug reports, ideas, documentation and code.
It is maintained by one person in their own time, so a review can take a few days.

## What helps

| You have | Do this |
| --- | --- |
| A bug | Open an [issue](https://github.com/igorlino/justz/issues) with the bug report form. Say what you ran, what you saw and what you expected, with the output of `justz --version` and `just --version`. |
| An idea | Open an [issue](https://github.com/igorlino/justz/issues) with the feature idea form. Say what you were trying to do. |
| A small fix: a typo, a wrong sentence in the docs, an obvious bug | Open a pull request. |
| A larger change: a new command, flag, check rule or registry field, or a change of behavior | Open an issue first, so we agree on the approach before you write the code. |
| A security problem | Do not open an issue. Follow [SECURITY.md](SECURITY.md). |
| A question about using `justz` | Read [FAQ and troubleshooting](docs/faq.md). If the answer is not there, open an issue with the bug report form: a question the docs do not answer is a gap in them. |

## Pull requests

1. Fork the repository and branch from `main`.
1. Make the change, with a test that fails without it.
1. Update the page that owns the fact, as [docs/writing-docs.md](docs/writing-docs.md) says, and add a line to `CHANGELOG.md` under Unreleased when users will notice the change.
1. Run `just ci`; it must pass.
1. Give the pull request a [Conventional Commits](https://www.conventionalcommits.org/) title, such as `feat(fmt): sort commands.json canonically`.
   Pull requests are squash-merged, so the title becomes the commit message.

The owner reviews every pull request before it is merged, as the [code signing policy](docs/code-signing.md#team-roles) requires.

[AGENTS.md](AGENTS.md) has the commands and the rules of the code, for people and agents alike.
A pull request written with an AI agent is welcome; you are responsible for it, so read and test it before you open it.

## License

By contributing, you agree that your contribution is licensed under the [MIT license](LICENSE) of this project.
