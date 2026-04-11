# Core Agent (The Brain)

This Python-based local agent analyzes Git repositories for security flaws and performance bottlenecks.

## Flow

1. API receives a repository URL via POST `/analyze`.
2. Analyzer component clones/fetches code.
3. Code is scanned for security and performance issues.
4. Results are returned to the Web Dashboard or Chrome Extension.

## Auth

Uses JWT for secure communication.

## Tests

Run tests with `pytest`.
