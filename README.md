# gh-mods

A GitHub CLI extension to run the charmbracelet/mods CLI with configuration from a `mods.yml` file in your repository's `.github` directory.

## Quickstart

**1. Create a `.github/mods.yml` file in your repository:**

```bash
mkdir -p .github
touch .github/mods.yml
# Edit .github/mods.yml with your mods configuration
```

**2. Install the `gh-mods` extension:**

```bash
gh extension install gpm-tools/gh-mods
```

## Usage

```bash
gh mods [arguments]
# Runs the mods command with config from .github/mods.yml in your repo
```

Each repository can have its own `mods.yml` configuration file to customize the behavior of the mods CLI tool.

