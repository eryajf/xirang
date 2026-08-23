#!/bin/sh

set -eu

script_dir=$(CDPATH= cd -P "$(dirname "$0")" && pwd)
project_dir=$(dirname "$script_dir")
cd "$project_dir"

preview_dir=$(mktemp -d "${TMPDIR:-/tmp}/xirang-preview.XXXXXX")
backend_bin="$preview_dir/xirang"
backend_status="$preview_dir/backend.status"
frontend_status="$preview_dir/frontend.status"
backend_pid=""
frontend_pid=""
preview_reference_menus=${ENABLE_REFERENCE_MENUS:-true}

cleanup() {
	cleanup_status=$1
	trap - EXIT INT TERM HUP
	wait_wrapper() {
		wait_pid=$1
		wait "$wait_pid" 2>/dev/null || true
	}

	if [ -n "$backend_pid" ] && [ ! -f "$backend_status" ]; then
		kill -TERM "$backend_pid" 2>/dev/null || true
	fi
	if [ -n "$frontend_pid" ] && [ ! -f "$frontend_status" ]; then
		kill -TERM "$frontend_pid" 2>/dev/null || true
	fi
	if [ -n "$backend_pid" ]; then
		wait_wrapper "$backend_pid"
	fi
	if [ -n "$frontend_pid" ]; then
		wait_wrapper "$frontend_pid"
	fi

	rm -f "$backend_bin" "$backend_status" "$frontend_status" \
		"$backend_status.tmp" "$frontend_status.tmp" || true
	if ! rmdir "$preview_dir" 2>/dev/null; then
		echo "preview cleanup could not remove $preview_dir" >&2
	fi
	exit "$cleanup_status"
}

run_wrapped() {
	wrapped_status=$1
	shift
	wrapped_child=""

	write_status() {
		printf '%s\n' "$1" > "$wrapped_status.tmp"
		mv "$wrapped_status.tmp" "$wrapped_status"
	}

	forward_and_finish() {
		forward_signal=$1
		trap '' INT TERM HUP
		if [ -n "$wrapped_child" ]; then
			kill -s "$forward_signal" "$wrapped_child" 2>/dev/null || true
			wrapped_code=0
			wait "$wrapped_child" || wrapped_code=$?
		else
			wrapped_code=1
		fi
		write_status "$wrapped_code"
		exit "$wrapped_code"
	}

	trap 'forward_and_finish INT' INT
	trap 'forward_and_finish TERM' TERM
	trap 'forward_and_finish HUP' HUP
	"$@" &
	wrapped_child=$!
	wrapped_code=0
	wait "$wrapped_child" || wrapped_code=$?
	trap - INT TERM HUP
	write_status "$wrapped_code"
	exit "$wrapped_code"
}

trap 'cleanup $?' EXIT
trap 'cleanup 130' INT
trap 'cleanup 143' TERM
trap 'cleanup 129' HUP

go build -trimpath -o "$backend_bin" ./main.go
run_wrapped "$backend_status" env SYSTEM_MODE=debug COOKIE_SECURE=false ENABLE_REFERENCE_MENUS="$preview_reference_menus" "$backend_bin" &
backend_pid=$!

startup_tick=0
while [ "$startup_tick" -lt 10 ]; do
	if [ -f "$backend_status" ]; then
		IFS= read -r first_status < "$backend_status"
		echo "backend exited before the frontend started" >&2
		exit "$first_status"
	fi
	startup_tick=$((startup_tick + 1))
	sleep 0.1
done

run_wrapped "$frontend_status" pnpm --dir ui dev &
frontend_pid=$!

while :; do
	if [ -f "$backend_status" ]; then
		IFS= read -r first_status < "$backend_status"
		exit "$first_status"
	fi
	if [ -f "$frontend_status" ]; then
		IFS= read -r first_status < "$frontend_status"
		exit "$first_status"
	fi
	sleep 0.1
done
