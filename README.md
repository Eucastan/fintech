# Fintech Wallet System (Go)

A secure, concurrent-safe wallet transfer system built in Go with Gin, GORM, and MySQL. Features user authentication, wallet management, atomic transfers, double-entry ledger, idempotency, transaction reversal, and reconciliation.

## Features

- **User Authentication**: Register, login with JWT (bcrypt hashing)
- **Wallet System**: One wallet per user (auto-created), balance in int64 (no float issues)
- **Transfers**: Atomic, row-locked, idempotent (via header), prevents self-transfer
- **Ledger**: Double-entry accounting with `BalanceAfter` for auditability
- **Admin Tools**: Transaction reversal (immutable, creates reverse transfer), wallet reconciliation
- **Security**: JWT auth, role-based middleware, idempotency keys
- **Concurrency Safe**: Row-level locking with `FOR UPDATE`

## Architecture

Typical Go + Gin + GORM structure:

## Setup

Clone and install dependencies
go mod tidy
