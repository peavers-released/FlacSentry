# Contributing to Audio Transcoder

First off, thank you for considering contributing to Audio Transcoder! It's people like you that make Audio Transcoder such a great tool.

## Code of Conduct

This project and everyone participating in it is governed by the [Code of Conduct](CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code. Please report unacceptable behavior to the project maintainers.

## How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check existing issues as you might find out that you don't need to create one. When you are creating a bug report, please include as many details as possible:

* Use a clear and descriptive title
* Describe the exact steps which reproduce the problem
* Provide specific examples to demonstrate the steps
* Describe the behavior you observed after following the steps
* Explain which behavior you expected to see instead and why
* Include logs and stack traces if applicable
* Include your environment details (OS, Go version, Docker version if applicable)

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. When creating an enhancement suggestion, please include:

* Use a clear and descriptive title
* Provide a step-by-step description of the suggested enhancement
* Provide specific examples to demonstrate the steps
* Describe the current behavior and explain which behavior you expected to see instead
* Explain why this enhancement would be useful

### Your First Code Contribution

Unsure where to begin contributing? You can start by looking through these issues:

* `good first issue` - issues which should only require a few lines of code
* `help wanted` - issues which should be a bit more involved than beginner issues

### Pull Requests

1. Fork the repo and create your branch from `main`
2. If you've added code that should be tested, add tests
3. If you've changed APIs, update the documentation
4. Ensure the test suite passes
5. Make sure your code lints
6. Issue that pull request!

## Development Setup

### Prerequisites

* Go 1.21 or higher
* FFmpeg installed
* Docker (optional, for testing Docker builds)
* Make (optional, for using Makefile commands)

### Setting Up Your Development Environment

1. Clone your fork:
```bash
git clone https://github.com/your-username/audio-transcoder.git
cd audio-transcoder
```

2. Install dependencies:
```bash
go mod download
```

3. Run tests to ensure everything is working:
```bash
go test ./...
```

4. Make your changes and test them:
```bash
# Run the application
go run cmd/audio-transcoder/main.go --input-dir=/test/input --output-dir=/test/output

# Run tests
go test ./...

# Run with race detector
go test -race ./...

# Check formatting
go fmt ./...

# Run linter (install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
golangci-lint run
```

## Style Guidelines

### Go Style

* Follow the [Effective Go](https://golang.org/doc/effective_go.html) guidelines
* Use `gofmt` to format your code
* Use meaningful variable and function names
* Add comments for exported functions and types
* Keep functions small and focused
* Handle errors explicitly
* Write tests for new functionality

### Commit Messages

* Use the present tense ("Add feature" not "Added feature")
* Use the imperative mood ("Move cursor to..." not "Moves cursor to...")
* Limit the first line to 72 characters or less
* Reference issues and pull requests liberally after the first line
* Consider starting the commit message with an applicable emoji:
    * 🎨 `:art:` when improving the format/structure of the code
    * 🐎 `:racehorse:` when improving performance
    * 📝 `:memo:` when writing docs
    * 🐛 `:bug:` when fixing a bug
    * 🔥 `:fire:` when removing code or files
    * ✅ `:white_check_mark:` when adding tests
    * 🔒 `:lock:` when dealing with security
    * ⬆️ `:arrow_up:` when upgrading dependencies
    * ⬇️ `:arrow_down:` when downgrading dependencies

### Testing

* Write unit tests for new functionality
* Ensure all tests pass before submitting PR
* Aim for at least 80% code coverage for new code
* Use table-driven tests where appropriate
* Mock external dependencies in unit tests
* Write integration tests for critical paths

Example test:

```go
func TestTranscoder_ProcessFile(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {
            name:    "valid FLAC file",
            input:   "test.flac",
            want:    "test.m4a",
            wantErr: false,
        },
        {
            name:    "invalid file",
            input:   "nonexistent.flac",
            want:    "",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

## Documentation

* Update README.md if you change functionality
* Add godoc comments to all exported types and functions
* Update configuration documentation if adding new options
* Include examples for complex features

## Release Process

1. Update version in relevant files
2. Update CHANGELOG.md
3. Create a pull request with version bump
4. After merge, tag the release
5. GitHub Actions will automatically build and release

## Questions?

Feel free to open an issue with your question or reach out to the maintainers directly.

Thank you for contributing! 🎉