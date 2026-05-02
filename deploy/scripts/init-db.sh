#!/bin/bash
set -e

echo "=== feifanMES Database Initialization ==="

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-3306}"
DB_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-changeme_mysql_root_pwd}"

echo "Connecting to MySQL at $DB_HOST:$DB_PORT..."

MYSQL_CMD="mysql -h $DB_HOST -P $DB_PORT -u root -p$DB_ROOT_PASSWORD"

# Wait for MySQL to be ready
echo ">> Waiting for MySQL..."
for i in $(seq 1 30); do
    if $MYSQL_CMD -e "SELECT 1" &>/dev/null; then
        echo "   MySQL is ready."
        break
    fi
    echo "   Attempt $i/30..."
    sleep 2
done

echo ""
echo ">> Creating databases..."

$MYSQL_CMD <<'EOF'
CREATE DATABASE IF NOT EXISTS feifan_mes
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

-- Create service-specific databases if needed
-- CREATE DATABASE IF NOT EXISTS feifan_mes_user
--     CHARACTER SET utf8mb4
--     COLLATE utf8mb4_unicode_ci;
-- CREATE DATABASE IF NOT EXISTS feifan_mes_order
--     CHARACTER SET utf8mb4
--     COLLATE utf8mb4_unicode_ci;
EOF

echo "   Database 'feifan_mes' ready."

echo ""
echo ">> Running schema migrations..."
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
MIGRATIONS_DIR="$SCRIPT_DIR/migrations"

if [ -d "$MIGRATIONS_DIR" ]; then
    for migration in $(ls "$MIGRATIONS_DIR"/*.sql 2>/dev/null | sort); do
        echo "   Applying: $(basename "$migration")"
        $MYSQL_CMD feifan_mes < "$migration"
    done
    echo "   All migrations applied."
else
    echo "   No migrations directory found at $MIGRATIONS_DIR"
    echo "   Place .sql migration files in $MIGRATIONS_DIR/ and re-run."
fi

echo ""
echo "=== Database initialization complete ==="
