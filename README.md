# scaffold

A fast CLI tool to manage and create projects from templates. Built with Go.

## Installation

```bash
git clone <repo>
cd scaffold
go build -o scaffold .

# Move to PATH (Linux/macOS)
mv scaffold /usr/local/bin/

# Windows: move scaffold.exe to a folder in your PATH
```

## Usage

### Create a project from a template

```bash
scaffold create my-app --template go-cli
```

Pass variables directly (skips interactive prompt):

```bash
scaffold create my-app --template go-cli --var author=John --var module_name=github.com/john/my-app
```

### List registered templates

```bash
scaffold list
```

### Register a template

```bash
scaffold add go-cli ./examples/go-cli
scaffold add go-cli ./examples/go-cli --description "Minimal Go CLI with cobra"
```

### Remove a template

```bash
scaffold remove go-cli
```

## Template Format

A template is a directory containing a `template.yaml` file:

```yaml
name: my-template
description: My awesome template
variables:
  - project_name
  - author

dirs:
  - path: src
  - path: src/components

files:
  - path: README.md
    content: |
      # {{project_name}}
      Author: {{author}}

  - path: src/index.ts
    content: |
      console.log("Hello from {{project_name}}!")
```

### Variables

Use `{{variable_name}}` syntax in both file paths and file content.

`project_name` is always available automatically (set to the project name argument).

## Bundled Examples

| Template        | Description                          |
|-----------------|--------------------------------------|
| `go-cli`        | Minimal Go CLI project using cobra   |
| `react-app`     | React + TypeScript app with Vite     |
| `python-script` | Simple Python CLI script             |

Register them:

```bash
scaffold add go-cli ./examples/go-cli
scaffold add react-app ./examples/react-app
scaffold add python-script ./examples/python-script
```
