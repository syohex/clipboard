# Clipboard

A simple Go library for writing text to the system clipboard across different platforms.

## Supported Platforms

- **Linux**: Uses `xsel` command for clipboard operations
- **WSL (Windows Subsystem for Linux)**: Uses Windows `clip.exe` utility

## Installation

```bash
go get github.com/syohex/clipboard
```

## Prerequisites

### Linux
Install `xsel` on your system:
