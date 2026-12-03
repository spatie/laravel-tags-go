---
title: Requirements
weight: 3
---

This package requires Go 1.27 or higher, Laravel Go `go.laravel.com v0.1.0`, and a database that supports JSON fields. SQLite, MySQL, MariaDB and PostgreSQL queries use the framework's database grammar. The integration suite runs with real SQLite databases.

Register your application's database driver explicitly. The package does not enable one for you.
