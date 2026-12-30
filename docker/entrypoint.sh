#!/bin/sh
# One container runs the web server plus the queue worker and scheduler,
# so a Coolify redeploy restarts all three on the new binary together.
set -e

APP=/app/labweb-campus

$APP migrate --force
$APP db:seed --force default

(while true; do $APP queue:work || true; sleep 2; done) &
(while true; do $APP schedule:work || true; sleep 2; done) &

exec $APP serve --host 0.0.0.0 --port 8090
