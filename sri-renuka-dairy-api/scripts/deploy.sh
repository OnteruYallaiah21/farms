#!/bin/sh
set -eu

echo "Production deployment is not automated from this repository."
echo "Build a tested image, run migrations once, then promote the same artifact."
exit 1
