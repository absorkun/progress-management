#!/bin/sh
[ "$SKIP_MIGRATE" != "true" ] && /bin/migrate
[ "$SKIP_SEED" != "true" ] && /bin/seed
exec /bin/app
