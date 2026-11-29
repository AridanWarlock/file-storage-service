#!/bin/sh
set -eu
umask 077

settings=$(docker compose config --environment)
value() { printf '%s\n' "$settings" | sed -n "s/^$1=//p"; }

uploads=$(value UPLOADS_HOST_DIR)
db_file=$(value POSTGRES_DB_FILE)
user_file=$(value POSTGRES_USER_FILE)
password_file=$(value POSTGRES_PASSWORD_FILE)
uploads=${uploads:-./uploads}
db_file=${db_file:-./secrets/postgres_db}
user_file=${user_file:-./secrets/postgres_user}
password_file=${password_file:-./secrets/postgres_password}

host_uid=$(id -u)
run_user=$(value FSS_USER)
if [ -z "$run_user" ]; then
    if [ "$host_uid" = 0 ]; then
        run_user=65532:65532
    else
        run_user="$host_uid:$(id -g)"
    fi
fi
case "$run_user" in
    0:*|0|root:*|root) printf '%s\n' 'FSS_USER must identify a non-root user.' >&2; exit 1 ;;
esac
export FSS_USER="$run_user"

if [ ! -d "$uploads" ]; then
    mkdir -p "$uploads"
    if [ "$host_uid" = 0 ]; then
        chown "$run_user" "$uploads"
    fi
fi

write_secret() {
    secret_path=$1
    secret_content=$2
    [ ! -e "$secret_path" ] || return 0
    mkdir -p "$(dirname "$secret_path")"
    (set -C; printf '%s\n' "$secret_content" > "$secret_path")
    if [ "$host_uid" = 0 ]; then
        chown "$run_user" "$secret_path"
    fi
}

database=$(value POSTGRES_DB)
username=$(value POSTGRES_USER)
write_secret "$db_file" "${database:-file_storage}"
write_secret "$user_file" "${username:-file_storage}"

if [ ! -e "$password_file" ]; then
    password=${POSTGRES_PASSWORD:-$(value POSTGRES_PASSWORD)}
    if [ -z "$password" ]; then
        password=$(openssl rand -hex 32)
    fi
    write_secret "$password_file" "$password"
fi

docker compose up --build --wait
address=$(docker compose port frontend 8080)
for attempt in 1 2 3 4 5 6 7 8 9 10; do
    if curl -fsS --max-time 2 "http://$address/" >/dev/null 2>&1 &&
        curl -fsS --max-time 2 "http://$address/api/v1/files?limit=1" >/dev/null 2>&1; then
        printf 'Open http://%s\n' "$address"
        exit 0
    fi
    sleep 1
done
printf '%s\n' 'The app did not become ready. Run docker compose logs frontend app.' >&2
exit 1
