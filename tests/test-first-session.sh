#!/bin/sh
set -eu
impl=$(realpath "$1")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin"
export PATH="$tmp/bin:$PATH" HOME="$tmp" XDG_CONFIG_HOME="$tmp/config"
export XDG_CURRENT_DESKTOP=XFCE TRACE="$tmp/actions" FAIL_THEME=0
cat > "$tmp/bin/confu-apply-theme" <<'CMD'
#!/bin/sh
echo theme >> "$TRACE"
test "$FAIL_THEME" = 0
CMD
cat > "$tmp/bin/confu-apply-layout" <<'CMD'
#!/bin/sh
test "$1" = --live
if test ! -f "$XDG_CONFIG_HOME/confu/live-layout-applied"; then
  echo layout >> "$TRACE"
  : > "$XDG_CONFIG_HOME/confu/live-layout-applied"
fi
CMD
chmod +x "$tmp"/bin/*
"$impl"
"$impl"
test "$(cat "$TRACE")" = "$(printf 'theme\nlayout\n')"
rm "$XDG_CONFIG_HOME/confu/initial-theme-applied"
: > "$TRACE"
"$impl"
test ! -s "$TRACE"
rm "$XDG_CONFIG_HOME/confu/"*
FAIL_THEME=1 "$impl" && exit 1
test ! -e "$XDG_CONFIG_HOME/confu/initial-theme-applied"
: > "$TRACE"
"$impl"
test "$(cat "$TRACE")" = "$(printf 'theme\nlayout\n')"
printf '%s\n' 'PASS: fresh login, repeated login, RC3 migration, failure retry'
