#!/bin/sh
set -eu

volume=/app/data
dataset_dir=${DATASET_DIR:-$volume/dataset}
train_dir="$dataset_dir/train"
seed="$volume/railway-seed.tar.gz"

if [ -n "${RAILWAY_ENVIRONMENT_ID:-}" ] && [ "${RAILWAY_VOLUME_MOUNT_PATH:-}" != "$volume" ]; then
    printf 'Pasang volume Railway pada %s.\n' "$volume" >&2
    exit 1
fi

if [ "${RAILWAY_BOOTSTRAP_ONLY:-0}" = "1" ]; then
    setup=$(mktemp -d /tmp/eigentsar-setup.XXXXXX)
    chmod 0755 "$setup"
    mkdir "$setup/api"
    printf 'EigenTsar sedang menyiapkan volume.\n' > "$setup/index.html"
    printf '{"status":"bootstrap"}\n' > "$setup/api/status"
    exec su-exec 1000:1000 busybox-extras httpd -f -p "0.0.0.0:${PORT:-8000}" -h "$setup"
fi

if [ ! -f "$train_dir/labels.csv" ]; then
    if [ -f "$seed" ]; then
        mkdir -p "$dataset_dir"
        if [ -e "$train_dir" ]; then
            rmdir "$train_dir" || {
                printf 'Folder train sudah berisi data tanpa labels.csv.\n' >&2
                exit 1
            }
        fi
        stage=$(mktemp -d "$dataset_dir/.seed.XXXXXX")
        trap 'rm -rf -- "$stage"' EXIT
        tar -xzf "$seed" -C "$stage"
        test -f "$stage/labels.csv"
        chown -R 1000:1000 "$stage"
        chmod 0755 "$stage"
        mv "$stage" "$train_dir"
        trap - EXIT
        printf 'Dataset resmi disalin ke volume.\n'
    elif [ -n "${RAILWAY_ENVIRONMENT_ID:-}" ]; then
        printf 'Unggah railway-seed.tar.gz ke root volume sebelum memulai.\n' >&2
        exit 1
    fi
fi

if [ "$(id -u)" -eq 0 ]; then
    exec su-exec 1000:1000 /app/eigentsar
fi
exec /app/eigentsar
