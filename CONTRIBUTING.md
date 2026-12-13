# Contributing to Orbis

Thank you for your interest in contributing to Orbis! Contributions of all kinds are welcome, including bug fixes, feature improvements, documentation updates, and new ideas.

## Getting Started

### 1. Fork the Repository

Fork the [Orbis repository](https://github.com/MuhammadSaim32/orbis) using the Fork button on GitHub.

### 2. Clone Your Fork

Clone your fork to your local machine:

```bash
git clone https://github.com/YOUR_USERNAME/orbis.git
cd orbis
```

### 3. Add the Upstream Remote

Add the original Orbis repository as an upstream remote:

```bash
git remote add upstream https://github.com/MuhammadSaim32/orbis.git
```

Verify your remotes:

```bash
git remote -v
```

- `origin` points to your fork.
- `upstream` points to the original repository.

### 4. Create a Branch

Create a separate branch for your changes:

```bash
git checkout -b feature/your-feature
```

Use a descriptive branch name, such as:

- `feature/process-inspection`
- `fix/storage-calculation`
- `docs/update-readme`

## Making Changes

- Keep changes focused and easy to understand.
- Follow existing Go coding conventions.
- Write clear and meaningful commit messages.
- Test your changes before submitting them.
- Update documentation when necessary.

## Submitting a Pull Request

### 1. Commit Your Changes

Stage and commit your changes:

```bash
git add .
git commit -m "feat: add your feature"
```

### 2. Push Your Branch

Push your branch to your fork:

```bash
git push origin feature/your-feature
```

### 3. Open a Pull Request

1. Visit your fork on GitHub.
2. Click **Compare & pull request**.
3. Make sure the base repository is `MuhammadSaim32/orbis`.
4. Set the base branch to `main`.
5. Describe your changes and submit the pull request.

## Keeping Your Fork Updated

Before starting new work, sync your local repository with the original project:

```bash
git checkout main
git fetch upstream
git merge upstream/main
git push origin main
```

## Reporting Bugs

If you find a bug, open a [GitHub issue](https://github.com/MuhammadSaim32/orbis/issues) with:

- A clear description of the problem.
- Steps to reproduce it.
- Expected behavior.
- Actual behavior.
- Relevant error messages or terminal output.

## Suggesting Features

Have an idea for improving Orbis? Open a GitHub issue explaining the proposed feature and why it would be useful.

Thank you for helping make Orbis better!