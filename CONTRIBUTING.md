# Contributing to Rhythmo

Thanks for your interest in contributing to this open source project!
Your contribution makes **Rhythmo** better for everyone

Please follow the [Code of Conduct](CODE_OF_CONDUCT.md) when taking part.

---

## How to contribute

1. **Fork the repository** and follow the [development setup](README.md#development-setup).
2. Create a new branch:

   ```bash
   git checkout -b feature/amazing-idea
   ```

3. Make your changes.
4. Add or update tests for what you changed.
5. Check your work:

   ```bash
   make verify
   ```

6. Commit with clear messages.
7. Push to your fork:

   ```bash
   git push origin feature/amazing-idea
   ```

8. Create a pull request. It will automatically be tested with GitHub Actions.

## Code style

- Go: format with `gofmt` before committing
- Java: follow standard Spring Boot conventions
- Prefer small, focused pull requests
- Document public functions and classes
- Only add dependencies with a free and open-source licence (`make audit` checks this)

## Licence of contributions

Rhythmo is released under the [MIT Licence](LICENSE) and so are contributions to it. You keep the copyright to your work and there is no contributor licence agreement to sign. Only submit work that you have the right to share. If you add files from another project, record their licence in [REUSE.toml](REUSE.toml).

## How decisions are made

Rhythmo is maintained by [ASPTechnologies Incorporation](https://github.com/ASPTechInc). Decisions are made in public, in issues, discussions and pull requests and the maintainers have the final say. Changes that add tracking, need a paid or closed service or stop people from taking their data with them will not be accepted. As the licence allows, anyone may fork the project.

## Git hooks

The project uses [husky](https://typicode.github.io/husky/) to check changes before they are committed and pushed. You need Node.js and npm to install the hooks:

```bash
npm install
```

**What they check**

- **Before each commit**: whitespace errors in staged files, Go formatting and `go vet` when Go files change and that the Java code compiles when the web application changes
- **Before each push**: `make verify`, which runs the Go, Java and website checks and tests

The [pre-commit](https://pre-commit.com/) configuration is still available for running its checks by hand. Do not run `pre-commit install`, because husky manages the hooks.

```bash
pipx install pre-commit
pre-commit run --all-files
```

## Need ideas?

Check the [issues](https://github.com/ASPTechInc/Rhythmo/issues) tab for:

- Good first issues
- Feature requests
- Bug fixes

## Questions or help

Please use [Discussions](https://github.com/ASPTechInc/Rhythmo/discussions) instead of [Issues](https://github.com/ASPTechInc/Rhythmo/issues) for:

- General questions
- Advice on setup
- Integration ideas

## Reporting problems privately

- **Security issues**: follow [SECURITY.md](SECURITY.md).
- **Unacceptable behaviour**: contact the maintainers through the [ASPTechInc GitHub profile](https://github.com/ASPTechInc) or use GitHub's **Report content** option on the comment, issue or pull request.
