#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
template="${1:-"$script_dir/.env.example"}"
output="${2:-"$script_dir/.env"}"

if [[ ! -f "$template" ]]; then
    printf 'Environment template not found: %s\n' "$template" >&2
    exit 1
fi

is_secret() {
    case "$1" in
        POSTGRES_PASSWORD|PGADMIN_DEFAULT_PASSWORD|JWT_SIGNING_KEY|SPENDING_TRACKER_ADMIN_PASSWORD|SPENDING_TRACKER_WRITER_PASSWORD)
            return 0
            ;;
        *)
            return 1
            ;;
    esac
}

new_secret() {
    openssl rand -base64 32 | tr '+/' '-_' | tr -d '=\n'
}

existing_value() {
    local key="$1"
    if [[ -f "$output" ]]; then
        awk -v key="$key" 'index($0, key "=") == 1 {
            value = substr($0, length(key) + 2)
            found = value
        } END { print found }' "$output"
    fi
}

output_dir="$(dirname -- "$output")"
mkdir -p "$output_dir"
temporary="$output.tmp.$$"
trap 'rm -f "$temporary"' EXIT

while IFS= read -r line || [[ -n "$line" ]]; do
    if [[ "$line" =~ ^([A-Z][A-Z0-9_]*)=(.*)$ ]]; then
        key="${BASH_REMATCH[1]}"
        template_value="${BASH_REMATCH[2]}"
        override="${!key-}"
        existing=""

        existing="$(existing_value "$key")"

        if [[ -n "$override" ]]; then
            printf '%s=%s\n' "$key" "$override"
        elif [[ -n "$existing" ]]; then
            printf '%s=%s\n' "$key" "$existing"
        elif is_secret "$key"; then
            printf '%s=%s\n' "$key" "$(new_secret)"
        else
            printf '%s=%s\n' "$key" "$template_value"
        fi
    else
        printf '%s\n' "$line"
    fi
done < "$template" > "$temporary"

mv -f -- "$temporary" "$output"
trap - EXIT
printf 'Created %s\n' "$output"
