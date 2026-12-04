#!/bin/sh

set -eu

destination="${1:?Usage: assemble-chart.sh <new-chart-directory>}"
helm_dir="$(cd "$(dirname "$0")" && pwd)"
repo_root="$(cd "${helm_dir}/../.." && pwd)"

mkdir "${destination}"
cp -R "${repo_root}/helm/olmv1/." "${destination}/"
# Overlay paths replace upstream files during the transition and supply them
# after the upstream copies are deleted.
cp -R "${helm_dir}/overlay/." "${destination}/"
