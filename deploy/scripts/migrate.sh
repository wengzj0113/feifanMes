#!/bin/bash
set -e

echo "=== feifanMES Database Migration ==="

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-3306}"
DB_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-changeme_mysql_root_pwd}"
DB_NAME="${MYSQL_DATABASE:-feifan_mes}"

# Check for Flyway CLI
if ! command -v flyway &>/dev/null; then
    echo "Error: Flyway CLI not found. Install it from:"
    echo "  https://flywaydb.org/documentation/usage/commandline/"
    echo ""
    echo "Or use init-db.sh for direct SQL execution."
    exit 1
fi

echo "Running Flyway migrations against $DB_HOST:$DB_PORT/$DB_NAME..."

flyway \
    -url="jdbc:mysql://$DB_HOST:$DB_PORT/$DB_NAME?useSSL=false&allowPublicKeyRetrieval=true" \
    -user="root" \
    -password="$DB_ROOT_PASSWORD" \
    -locations="filesystem:$(cd "$(dirname "$0")/migrations" && pwd)" \
    -baselineOnMigrate="true" \
    -baselineVersion="0" \
    -outOfOrder="false" \
    migrate

echo ""
echo "=== Migration complete ==="
