#!/bin/bash
# init-db.sh — Creates all service databases and a dev tenant database.
# Runs inside the PostgreSQL container as an init script.
set -e

echo "==> Creating service databases..."

# Control-plane database for tenant-service
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE tenant_service;
EOSQL

# Dev tenant database (simulates a provisioned tenant)
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE tenant_dev;
EOSQL

echo "==> All databases created."
