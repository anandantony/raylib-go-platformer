# Raylib Go Platformer

A 2D platformer game built with Go and the Raylib-go bindings.

## Overview

Basic platformer game framework using Raylib for graphics (and optionally audio).

## Requirements

- Go 1.25.4+
- `raylib.dll` available at runtime (for Windows)

## Install

```bash
git clone <repo>
cd raylib-go-platformer
go mod download
```

## Run

```bash
go run .
```

## Build (Windows)

```bash
go build -o platformer.exe .
```

Make sure `raylib.dll` is available next to `platformer.exe` (or on your PATH).

## Project Structure

```text
.
├─ assets/
│  ├─ audio/
│  │  ├─ music/
│  │  └─ sfx/
│  └─ images/
├─ src/
│  ├─ constants/
│  │  └─ scenes.go
│  └─ app.go
├─ main.go
├─ go.mod
└─ go.sum
```