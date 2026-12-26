#!/bin/sh
set -e
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root/assets/js"
npm install lodash@latest moment@latest qs@latest js-yaml@latest uuid@latest --no-fund --no-audit
npx --yes esbuild node_modules/uuid/dist/index.js --bundle --format=iife --global-name=UUID --outfile="$root/share/script/js/uuid.js"
mkdir -p "$root/share/script/js"
{
	cat node_modules/lodash/lodash.js
	echo
	cat node_modules/moment/moment.js
	echo
	cat node_modules/qs/dist/qs.js
	echo
	cat node_modules/js-yaml/dist/browser/js-yaml.umd.min.js
	echo
	cat "$root/share/script/js/uuid.js"
	echo
	echo "lodash = _;"
	echo "QS = Qs;"
	echo "YAML = jsyaml;"
	echo "function isEmpty(value, allowEmptyString) {"
	echo "  return value == null || (allowEmptyString ? false : value === \"\") || (Array.isArray(value) && value.length === 0);"
	echo "}"
} > "$root/share/script/js/libs.js"
rm -f "$root/share/script/js/uuid.js"
