#!/bin/sh
set -eu

# Accept only an origin, with no syntax that could escape the Nginx directive.
if ! printf '%s\n' "${API_UPSTREAM:-}" | awk '
    NR == 1 && /^https?:\/\/([A-Za-z0-9][A-Za-z0-9.-]*|\[[0-9A-Fa-f:.]+\])(:[0-9]{1,5})?$/ {
        valid = 1
        if (match($0, /:[0-9]+$/)) {
            port = substr($0, RSTART + 1) + 0
            if (port < 1 || port > 65535) valid = 0
        }
    }
    END { exit !(NR == 1 && valid) }
'; then
    printf '%s\n' 'API_UPSTREAM must be an HTTP(S) origin such as http://app:8080, without a path.' >&2
    exit 1
fi

check_limit() {
    case "$2" in
        ''|*[!0-9]*) ;;
        *) if [ "$2" -gt 0 ] 2>/dev/null && [ "$2" -le "$3" ] 2>/dev/null; then return; fi ;;
    esac
    printf '%s must be an integer between 1 and %s.\n' "$1" "$3" >&2
    exit 1
}

check_limit UPLOAD_MAX_FILES "$UPLOAD_MAX_FILES" 1000
check_limit UPLOAD_MAX_FILE_BYTES "$UPLOAD_MAX_FILE_BYTES" 9007199254740991
check_limit UPLOAD_MAX_BODY_BYTES "$UPLOAD_MAX_BODY_BYTES" 9007199254740991
if [ "$UPLOAD_MAX_BODY_BYTES" -lt "$UPLOAD_MAX_FILE_BYTES" ]; then
    printf '%s\n' 'UPLOAD_MAX_BODY_BYTES must be at least UPLOAD_MAX_FILE_BYTES.' >&2
    exit 1
fi

envsubst '${UPLOAD_MAX_FILES} ${UPLOAD_MAX_FILE_BYTES} ${UPLOAD_MAX_BODY_BYTES}' \
    < /etc/nginx/index.html.template > /usr/share/nginx/html/index.html
