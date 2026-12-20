#!/bin/sh
set -eu
mc alias set local http://minio:9000 "$(cat "$MINIO_ROOT_USER_FILE")" "$(cat "$MINIO_ROOT_PASSWORD_FILE")"
mc mb --ignore-existing local/memory
mc version enable local/memory
mc admin user add local "$(cat "$MINIO_APP_USER_FILE")" "$(cat "$MINIO_APP_PASSWORD_FILE")" || true
cat >/tmp/policy.json <<'JSON'
{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["s3:GetObject","s3:PutObject","s3:DeleteObject","s3:ListBucket","s3:GetBucketVersioning"],"Resource":["arn:aws:s3:::memory","arn:aws:s3:::memory/*"]}]}
JSON
mc admin policy create local memory-app /tmp/policy.json || true
mc admin policy attach local memory-app --user "$(cat "$MINIO_APP_USER_FILE")" || true
